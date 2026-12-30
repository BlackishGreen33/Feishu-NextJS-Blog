package firebase

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"feishu-nextjs-blog/internal/httpx"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/jwt"
)

func databaseURL() string { return strings.TrimRight(httpx.Env("NEXT_PUBLIC_FIREBASE_DB_URL"), "/") }

func Configured() bool {
	return databaseURL() != "" && httpx.Env("FIREBASE_ADMIN_PROJECT_ID") != "" &&
		httpx.Env("FIREBASE_ADMIN_CLIENT_EMAIL") != "" && httpx.Env("FIREBASE_ADMIN_PRIVATE_KEY") != ""
}

var client = &http.Client{Timeout: 15 * time.Second}

var adminTokens = sync.OnceValue(func() oauth2.TokenSource {
	config := jwt.Config{
		Email:      httpx.Env("FIREBASE_ADMIN_CLIENT_EMAIL"),
		PrivateKey: []byte(strings.ReplaceAll(httpx.Env("FIREBASE_ADMIN_PRIVATE_KEY"), `\n`, "\n")),
		TokenURL:   "https://oauth2.googleapis.com/token",
		Scopes:     []string{"https://www.googleapis.com/auth/firebase.database", "https://www.googleapis.com/auth/userinfo.email"},
	}
	return config.TokenSource(context.WithValue(context.Background(), oauth2.HTTPClient, client))
})

type database struct{ admin bool }

var admin = database{admin: true}
var public = database{}
var errConflict = errors.New("Firebase transaction conflict")

func (db database) request(ctx context.Context, method, path string, query url.Values, data, dst any, headers http.Header) (string, error) {
	u, err := url.Parse(databaseURL())
	if err != nil || u.Host == "" || u.User != nil || (u.Scheme != "https" && u.Hostname() != "localhost" && u.Hostname() != "127.0.0.1" && u.Hostname() != "::1") {
		return "", errors.New("Invalid Firebase database URL")
	}
	u.Path += "/" + path + ".json"
	u.RawQuery = query.Encode()
	var body io.Reader
	if method != http.MethodGet {
		b, err := json.Marshal(data)
		if err != nil {
			return "", err
		}
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, u.String(), body)
	if err != nil {
		return "", err
	}
	if headers != nil {
		req.Header = headers
	}
	req.Header.Set("Content-Type", "application/json")
	if db.admin {
		if !Configured() {
			return "", errors.New("Firebase Admin is not configured")
		}
		token, err := adminTokens().Token()
		if err != nil {
			return "", errors.New("Firebase Admin authentication failed")
		}
		token.SetAuthHeader(req)
	}
	res, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusPreconditionFailed {
		return "", errConflict
	}
	if res.StatusCode/100 != 2 {
		msg, _ := io.ReadAll(io.LimitReader(res.Body, 4096))
		return "", fmt.Errorf("Firebase DB error %d: %s", res.StatusCode, msg)
	}
	if dst != nil {
		err = json.NewDecoder(res.Body).Decode(dst)
	} else {
		_, err = io.Copy(io.Discard, res.Body)
	}
	return res.Header.Get("ETag"), err
}

func Read(ctx context.Context, path string, dst any) error {
	return Query(ctx, path, nil, dst)
}

func Query(ctx context.Context, path string, query url.Values, dst any) error {
	_, err := admin.request(ctx, http.MethodGet, path, query, nil, dst, nil)
	return err
}

func Write(ctx context.Context, path string, data any) error {
	_, err := admin.request(ctx, http.MethodPut, path, nil, data, nil, nil)
	return err
}

func Transaction(ctx context.Context, path string, update func(json.RawMessage) (any, bool, error)) (bool, error) {
	return admin.transaction(ctx, path, update)
}

func (db database) transaction(ctx context.Context, path string, update func(json.RawMessage) (any, bool, error)) (bool, error) {
	for range 25 {
		var current json.RawMessage
		tag, err := db.request(ctx, http.MethodGet, path, nil, nil, &current, http.Header{"X-Firebase-Etag": {"true"}})
		if err != nil {
			return false, err
		}
		if tag == "" {
			return false, errors.New("Missing Firebase ETag")
		}
		next, commit, err := update(current)
		if err != nil || !commit {
			return false, err
		}
		_, err = db.request(ctx, http.MethodPut, path, nil, next, nil, http.Header{"If-Match": {tag}})
		if !errors.Is(err, errConflict) {
			return err == nil, err
		}
	}
	return false, errConflict
}
