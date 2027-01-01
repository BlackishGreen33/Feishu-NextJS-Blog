package guestbook

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	fixtureProject = "guestbook-test"
	fixturePath    = "/guestbook/messages"
	memberUID      = "test-member-subject"
	ownerUID       = "test-owner-subject"
	adminUID       = "test-admin-subject"
	memberEmail    = "member-private@example.invalid"
	ownerEmail     = "owner-private@example.invalid"
)

type fixtureTransport func(*http.Request) (*http.Response, error)

func (f fixtureTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

type guestbookFixture struct {
	key     *rsa.PrivateKey
	mux     *http.ServeMux
	records map[string]map[string]any
	writes  int
}

func newGuestbookFixture(t *testing.T) *guestbookFixture {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	publicKey, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	const database = "http://127.0.0.1:1"
	t.Setenv("NEXT_PUBLIC_FIREBASE_DB_URL", database)
	t.Setenv("NEXT_PUBLIC_FIREBASE_CHAT_DB", strings.TrimPrefix(fixturePath, "/"))
	t.Setenv("FIREBASE_ADMIN_PROJECT_ID", fixtureProject)
	t.Setenv("FIREBASE_ADMIN_CLIENT_EMAIL", "service@example.invalid")
	t.Setenv("FIREBASE_ADMIN_PRIVATE_KEY", string(pem.EncodeToMemory(&pem.Block{
		Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key),
	})))
	t.Setenv("GUESTBOOK_ADMIN_UIDS", adminUID)
	setFixtureContact(t, ownerEmail)

	f := &guestbookFixture{key: key, mux: http.NewServeMux(), records: map[string]map[string]any{}}
	f.mux.HandleFunc("GET "+fixturePath, List)
	f.mux.HandleFunc("POST "+fixturePath, Create)
	f.mux.HandleFunc("DELETE "+fixturePath+"/{id}", Delete)
	f.mux.HandleFunc("PATCH "+fixturePath+"/{id}/moderation", Moderate)

	transport := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = transport })
	http.DefaultTransport = fixtureTransport(func(r *http.Request) (*http.Response, error) {
		res := &http.Response{StatusCode: http.StatusOK, Header: make(http.Header)}
		res.Header.Set("Content-Type", "application/json")
		var body any
		switch {
		case r.Method == http.MethodGet && r.URL.String() == certURL:
			body = map[string]string{"test-key": string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: publicKey}))}
		case r.Method == http.MethodPost && r.URL.String() == "https://oauth2.googleapis.com/token":
			body = map[string]any{"access_token": "local-test-token", "token_type": "Bearer", "expires_in": 3600}
		case r.URL.Scheme+"://"+r.URL.Host == database:
			path := strings.TrimSuffix(r.URL.Path, ".json")
			res.Header.Set("ETag", `"test-version"`)
			switch r.Method {
			case http.MethodGet:
				body = f.records[path]
				if path == fixturePath {
					messages := map[string]map[string]any{}
					for path, record := range f.records {
						if id, ok := strings.CutPrefix(path, fixturePath+"/"); ok {
							messages[id] = record
						}
					}
					body = messages
				}
			case http.MethodPut:
				var record map[string]any
				if err := json.NewDecoder(r.Body).Decode(&record); err != nil {
					return nil, err
				}
				f.records[path] = record
				f.writes++
				body = record
			default:
				return nil, fmt.Errorf("unexpected mock database method %s", r.Method)
			}
		default:
			return nil, fmt.Errorf("unexpected outbound guestbook test request")
		}
		data, err := json.Marshal(body)
		res.Body = io.NopCloser(strings.NewReader(string(data)))
		return res, err
	})
	return f
}

func setFixtureContact(t *testing.T, email string) {
	t.Helper()
	previous := siteContactEmail
	t.Cleanup(func() { siteContactEmail = previous })
	config, err := json.Marshal(map[string]string{"email": email})
	if err != nil {
		t.Fatal(err)
	}
	siteContactEmail = parseSiteContactEmail(config)
}

func (f *guestbookFixture) token(t *testing.T, uid, email, name string) string {
	t.Helper()
	now := time.Now()
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject: uid, Issuer: "https://securetoken.google.com/" + fixtureProject,
			Audience: jwt.ClaimStrings{fixtureProject}, IssuedAt: jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour)),
		},
		AuthTime: jwt.NewNumericDate(now), Email: email, Name: name, Picture: "/images/test-avatar.png",
	})
	token.Header["kid"] = "test-key"
	value, err := token.SignedString(f.key)
	if err != nil {
		t.Fatal(err)
	}
	return value
}

func (f *guestbookFixture) request(t *testing.T, method, path, body, token string, status int) map[string]any {
	t.Helper()
	r := httptest.NewRequest(method, fixturePath+path, strings.NewReader(body))
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	f.mux.ServeHTTP(w, r)
	if w.Code != status {
		t.Fatalf("%s returned %d, want %d", method, w.Code, status)
	}
	if status < 300 && w.Header().Get("Cache-Control") != "private, no-store" {
		t.Fatal("guestbook response is cacheable")
	}
	for _, field := range []string{`"uid"`, `"email"`} {
		if strings.Contains(w.Body.String(), field) {
			t.Errorf("response contains private JSON field %s", field)
		}
	}
	for _, private := range []string{memberUID, ownerUID, adminUID, memberEmail, ownerEmail} {
		if strings.Contains(w.Body.String(), private) {
			t.Fatal("response contains a private author or viewer field")
		}
	}
	var payload map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	return payload
}

func TestGuestbookPublicResponses(t *testing.T) {
	f := newGuestbookFixture(t)
	owner := map[string]any{
		"uid": ownerUID, "email": ownerEmail, "name": "Site Owner", "message": "Welcome",
		"created_at": "2025-01-01T00:00:00.000Z", "is_show": true,
		"private": map[string]any{"author": map[string]any{"uid": ownerUID, "email": ownerEmail}},
	}
	f.records[fixturePath+"/owner"] = owner
	f.records[fixturePath+"/member"] = map[string]any{
		"uid": memberUID, "email": memberEmail, "name": "Member", "created_at": "2025-01-02T00:00:00.000Z",
	}
	f.records[fixturePath+"/legacy"] = map[string]any{
		"email": memberEmail, "name": "Member-Private", "createdAt": float64(1735862400000),
	}
	f.records[fixturePath+"/admin"] = map[string]any{
		"uid": adminUID, "name": "Moderator", "created_at": "2025-01-03T00:00:00.000Z",
	}
	f.records[fixturePath+"/hidden"] = map[string]any{"is_show": false, "createdAt": float64(1735948800000)}
	f.records[fixturePath+"/deleted"] = map[string]any{"deletedAt": float64(1736035200000), "createdAt": float64(1735948800000)}
	memberToken := f.token(t, memberUID, memberEmail, "")
	ownerToken := f.token(t, ownerUID, ownerEmail, "Site Owner")
	adminToken := f.token(t, adminUID, "admin@example.invalid", "Moderator")
	const invalidToken = "invalid-test-token"

	for _, tc := range []struct {
		name, token, own string
		moderator        bool
	}{
		{name: "anonymous list"},
		{name: "invalid bearer list", token: invalidToken},
		{name: "member list", token: memberToken, own: "member"},
		{name: "site owner list", token: ownerToken, own: "owner"},
		{name: "admin list", token: adminToken, own: "admin", moderator: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			response := f.request(t, http.MethodGet, "", "", tc.token, http.StatusOK)
			expectViewer(t, response, tc.own != "", tc.moderator)
			items := expectMessages(t, response, "owner", "member", "admin", "legacy")
			for _, item := range items {
				id := item["id"]
				own := id == tc.own
				expectFlags(t, item, id == "owner", own, own || tc.moderator)
			}
			if items[3]["name"] != "Guest" || items[3]["created_at"] != "2025-01-03T00:00:00.000Z" {
				t.Fatal("legacy display name or timestamp was not projected correctly")
			}
		})
	}

	t.Run("anonymous pagination excludes hidden and deleted records", func(t *testing.T) {
		first := f.request(t, http.MethodGet, "?limit=2", "", "", http.StatusOK)
		expectMessages(t, first, "admin", "legacy")
		next, ok := first["nextCursor"].(string)
		if !ok || next == "" || first["hasMore"] != true {
			t.Fatal("missing cursor for more public messages")
		}
		second := f.request(t, http.MethodGet, "?limit=2&cursor="+url.QueryEscape(next), "", "", http.StatusOK)
		expectMessages(t, second, "owner", "member")
		if second["hasMore"] != false || second["nextCursor"] != nil {
			t.Fatal("unexpected cursor after the last page")
		}
	})

	t.Run("existing owner badge without an owner environment variable", func(t *testing.T) {
		t.Setenv("GUESTBOOK_OWNER_EMAIL", "")
		response := f.request(t, http.MethodGet, "", "", adminToken, http.StatusOK)
		items := expectMessages(t, response, "owner", "member", "admin", "legacy")
		expectFlags(t, items[0], true, false, true)
		expectFlags(t, items[2], false, true, true)
		expectViewer(t, response, true, true)
	})

	for _, tc := range []struct {
		name, email string
		owners      []string
	}{
		{name: "empty site contact"},
		{name: "blank site contact", email: " \t "},
		{name: "site contact comparison keeps the original casing rule", email: strings.ToUpper(ownerEmail)},
		{name: "changed site contact", email: memberEmail, owners: []string{"member", "legacy"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			setFixtureContact(t, tc.email)
			response := f.request(t, http.MethodGet, "", "", adminToken, http.StatusOK)
			ids := []string{"owner", "member", "admin", "legacy"}
			items := expectMessages(t, response, ids...)
			for i, id := range ids {
				expectFlags(t, items[i], slices.Contains(tc.owners, id), id == "admin", true)
			}
			expectViewer(t, response, true, true)
		})
	}

	t.Run("unconfigured list has an anonymous viewer", func(t *testing.T) {
		t.Setenv("NEXT_PUBLIC_FIREBASE_CHAT_DB", "")
		response := f.request(t, http.MethodGet, "", "", adminToken, http.StatusOK)
		expectMessages(t, response)
		expectViewer(t, response, false, false)
		if response["configured"] != false {
			t.Fatal("expected an unconfigured list")
		}
	})

	for _, tc := range []struct {
		name, method, path, body, token string
		status                          int
	}{
		{"anonymous create", http.MethodPost, "", `{"message":"Hello"}`, "", http.StatusUnauthorized},
		{"anonymous delete", http.MethodDelete, "/member", "", "", http.StatusUnauthorized},
		{"anonymous moderation", http.MethodPatch, "/owner/moderation", `{"status":"hidden"}`, "", http.StatusUnauthorized},
		{"invalid bearer create", http.MethodPost, "", `{"message":"Hello"}`, invalidToken, http.StatusUnauthorized},
		{"invalid bearer delete", http.MethodDelete, "/member", "", invalidToken, http.StatusUnauthorized},
		{"invalid bearer moderation", http.MethodPatch, "/owner/moderation", `{"status":"hidden"}`, invalidToken, http.StatusUnauthorized},
		{"member cannot delete another author", http.MethodDelete, "/owner", `{"canDelete":true,"isOwnMessage":true}`, memberToken, http.StatusForbidden},
		{"member cannot delete a record without UID", http.MethodDelete, "/legacy", "", memberToken, http.StatusForbidden},
		{"site owner cannot moderate", http.MethodPatch, "/owner/moderation", `{"status":"hidden","canModerate":true}`, ownerToken, http.StatusForbidden},
		{"admin cannot write an unknown status", http.MethodPatch, "/owner/moderation", `{"status":"unknown"}`, adminToken, http.StatusBadRequest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			writes := f.writes
			response := f.request(t, tc.method, tc.path, tc.body, tc.token, tc.status)
			if len(response) != 1 || response["error"] == nil || f.writes != writes {
				t.Fatal("rejected operation wrote to Firebase or returned a message")
			}
		})
	}

	t.Run("create keeps private storage and uses a generic name", func(t *testing.T) {
		response := f.request(t, http.MethodPost, "", `{"message":" Hello ","isSiteOwner":true}`, memberToken, http.StatusCreated)
		expectViewer(t, response, true, false)
		item, _ := response["message"].(map[string]any)
		expectFlags(t, item, false, true, true)
		id, _ := item["id"].(string)
		stored := f.records[fixturePath+"/"+id]
		if id == "" || item["name"] != "Guest" || item["message"] != "Hello" || stored["name"] != "Guest" ||
			stored["uid"] != memberUID || stored["email"] != memberEmail || stored["status"] != "published" ||
			stored["is_show"] != true || stored["createdAt"] == nil || stored["updated_at"] == nil || len(stored) != 14 {
			t.Fatal("create changed the storage contract or exposed a derived name")
		}
	})

	for _, tc := range []struct{ name, token, id string }{
		{"author soft deletes their own message", memberToken, "member"},
		{"admin soft deletes a legacy message", adminToken, "legacy"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			response := f.request(t, http.MethodDelete, "/"+tc.id, "", tc.token, http.StatusOK)
			expectViewer(t, response, true, tc.token == adminToken)
			expectRemoved(t, response, f.records[fixturePath+"/"+tc.id], "deleted")
		})
	}

	t.Run("admin hides, republishes and deletes a message", func(t *testing.T) {
		for _, status := range []string{"hidden", "published", "deleted"} {
			t.Run(status, func(t *testing.T) {
				response := f.request(t, http.MethodPatch, "/owner/moderation", `{"status":"`+status+`"}`, adminToken, http.StatusOK)
				list := f.request(t, http.MethodGet, "", "", "", http.StatusOK)
				stored := f.records[fixturePath+"/owner"]
				expectViewer(t, response, true, true)
				if status == "published" {
					item, _ := response["message"].(map[string]any)
					expectFlags(t, item, true, false, true)
					if item["id"] != "owner" || stored["deleted_at"] != nil || stored["is_show"] != true {
						t.Fatal("republishing failed to restore the public message")
					}
				} else {
					expectRemoved(t, response, stored, status)
				}
				items, _ := list["messages"].([]any)
				visible := slices.ContainsFunc(items, func(item any) bool { return item.(map[string]any)["id"] == "owner" })
				if visible != (status == "published") || stored["email"] != ownerEmail || stored["uid"] != ownerUID || stored["private"] == nil {
					t.Fatal("moderation visibility or legacy storage changed incorrectly")
				}
			})
		}
	})
}

func TestGuestbookPublicDisplayNamePrivacy(t *testing.T) {
	f := newGuestbookFixture(t)
	mailbox := "display-name-fixture" + "@" + "example.invalid"
	body := "Fixture message references " + mailbox
	prefix, _, _ := strings.Cut(memberEmail, "@")
	const legacyID = "legacy-display-name"
	legacyPath := fixturePath + "/" + legacyID

	for _, tc := range []struct {
		name, display, email, want string
		missingEmail               bool
	}{
		{name: "missing author email", display: mailbox, want: "Guest", missingEmail: true},
		{name: "empty author email with padded uppercase address", display: " \t" + strings.ToUpper(mailbox) + " ", want: "Guest"},
		{name: "different author email", display: mailbox, email: memberEmail, want: "Guest"},
		{name: "old email account prefix", display: " " + strings.ToUpper(prefix) + " ", email: memberEmail, want: "Guest"},
		{name: "author uid as display name", display: " " + memberUID + " ", want: "Guest"},
		{name: "ordinary nickname", display: " Tea Club ", want: "Tea Club"},
		{name: "standalone mention", display: "@teammate", want: "@teammate"},
		{name: "nickname with mention", display: "Riley @teammate", want: "Riley @teammate"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			record := map[string]any{"name": tc.display, "uid": memberUID, "message": body}
			if !tc.missingEmail {
				record["email"] = tc.email
			}
			f.records[legacyPath] = record
			response := f.request(t, http.MethodGet, "", "", "", http.StatusOK)
			message := expectMessages(t, response, legacyID)[0]
			if message["name"] != tc.want || message["message"] != body || f.records[legacyPath]["name"] != tc.display {
				t.Fatal("public display name or unchanged message content did not match the expected behavior")
			}
		})
	}

	t.Run("creating a message sanitizes only the public name", func(t *testing.T) {
		token := f.token(t, memberUID, "", mailbox)
		response := f.request(t, http.MethodPost, "", fmt.Sprintf(`{"message":%q}`, body), token, http.StatusCreated)
		message, _ := response["message"].(map[string]any)
		expectFlags(t, message, false, true, true)
		id, _ := message["id"].(string)
		if message["name"] != "Guest" || message["message"] != body || f.records[fixturePath+"/"+id]["name"] != mailbox {
			t.Fatal("creating a message did not preserve the stored name and sanitize the public name")
		}
	})

	t.Run("republishing sanitizes the public name and keeps the owner badge", func(t *testing.T) {
		f.records[legacyPath] = map[string]any{"name": mailbox, "email": ownerEmail, "uid": ownerUID, "message": body, "status": "hidden"}
		token := f.token(t, adminUID, "", "Moderator")
		response := f.request(t, http.MethodPatch, "/"+legacyID+"/moderation", `{"status":"published"}`, token, http.StatusOK)
		message, _ := response["message"].(map[string]any)
		expectFlags(t, message, true, false, true)
		if message["name"] != "Guest" || message["message"] != body || f.records[legacyPath]["name"] != mailbox {
			t.Fatal("republishing did not preserve the stored name and sanitize the public name")
		}
	})
}

func expectMessages(t *testing.T, response map[string]any, ids ...string) []map[string]any {
	t.Helper()
	items, ok := response["messages"].([]any)
	if !ok || len(items) != len(ids) {
		t.Fatalf("got %d messages, want %d", len(items), len(ids))
	}
	messages := make([]map[string]any, len(items))
	for i, item := range items {
		messages[i], _ = item.(map[string]any)
		if messages[i]["id"] != ids[i] {
			t.Fatalf("unexpected message at index %d", i)
		}
	}
	return messages
}

func expectViewer(t *testing.T, response map[string]any, authenticated, moderator bool) {
	t.Helper()
	v, _ := response["viewer"].(map[string]any)
	if len(v) != 2 || v["isAuthenticated"] != authenticated || v["canModerate"] != moderator {
		t.Fatal("unexpected public viewer fields or permissions")
	}
}

func expectFlags(t *testing.T, message map[string]any, owner, own, canDelete bool) {
	t.Helper()
	if len(message) != 8 || message["isSiteOwner"] != owner || message["isOwnMessage"] != own || message["canDelete"] != canDelete {
		t.Fatal("unexpected public message fields or permissions")
	}
}

func expectRemoved(t *testing.T, response, record map[string]any, status string) {
	t.Helper()
	value, ok := response["message"]
	if !ok || value != nil || record["status"] != status || record["is_show"] != false || record["updated_at"] == nil ||
		(record["deletedAt"] != nil && record["deleted_at"] != nil) != (status == "deleted") {
		t.Fatal("removed message was returned or its Firebase status was not saved")
	}
}
