package guestbook

import (
	"cmp"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf16"

	"feishu-nextjs-blog/internal/firebase"
	"feishu-nextjs-blog/internal/httpx"
)

func fail(w http.ResponseWriter, status int, message string) {
	httpx.JSON(w, status, map[string]string{"error": message})
}

func respond(w http.ResponseWriter, status int, m messageRecord, v viewer, viewerUID string) {
	w.Header().Set("Cache-Control", "private, no-store")
	var message *publicMessage
	if m.Visible {
		item := m.public(v, viewerUID)
		message = &item
	}
	httpx.JSON(w, status, map[string]any{"message": message, "viewer": v})
}

func reserve(ctx context.Context, path, uid string) (bool, error) {
	root := path
	if i := strings.LastIndex(path, "/"); i >= 0 {
		root = path[:i]
	}
	now := float64(time.Now().UnixMilli())
	return firebase.Transaction(ctx, root+"/meta/rate-limits/"+uid, func(raw json.RawMessage) (any, bool, error) {
		var value any
		if err := json.Unmarshal(raw, &value); err != nil {
			return nil, false, err
		}
		record, _ := value.(map[string]any)
		count, _ := record["count"].(float64)
		start, ok := record["windowStartedAt"].(float64)
		if !ok {
			start = now
		}
		if now-start >= 60000 {
			start, count = now, 0
		}
		if count >= 3 {
			return nil, false, nil
		}
		return map[string]float64{"count": count + 1, "updatedAt": now, "windowStartedAt": start}, true, nil
	})
}

func Create(w http.ResponseWriter, r *http.Request) {
	path := configuredPath()
	if path == "" {
		fail(w, 503, "Guestbook is not configured yet.")
		return
	}
	var body map[string]any
	err := httpx.Decode(w, r, &body)
	text, _ := body["message"].(string)
	text = strings.TrimSpace(text)
	if err != nil || text == "" {
		fail(w, 400, "Message content is required.")
		return
	}
	if len(utf16.Encode([]rune(text))) > 500 {
		fail(w, 400, "Message is too long.")
		return
	}
	v, c := authenticate(r)
	if !v.IsAuthenticated {
		fail(w, 401, "Please sign in before sending a message.")
		return
	}
	ok, err := reserve(r.Context(), path, c.Subject)
	if err != nil {
		fail(w, 500, "Guestbook request failed.")
		return
	}
	if !ok {
		fail(w, 429, "You are sending messages too quickly. Please try again later.")
		return
	}

	now := time.Now().UnixMilli()
	m := messageRecord{
		cursor:    cursor{Created: iso(now), ID: rand.Text()},
		CreatedAt: now, Updated: iso(now), UpdatedAt: now,
		Email: c.Email, UID: c.Subject, Image: cmp.Or(c.Picture, profileImage),
		Name: cmp.Or(strings.TrimSpace(c.Name), "Guest"), Message: text, Status: "published", Visible: true,
	}
	if err := firebase.Write(r.Context(), path+"/"+m.ID, m); err != nil {
		fail(w, 500, "Guestbook request failed.")
		return
	}
	respond(w, 201, m, v, c.Subject)
}

func Delete(w http.ResponseWriter, r *http.Request) {
	update(w, r, false)
}

func Moderate(w http.ResponseWriter, r *http.Request) {
	update(w, r, true)
}

func update(w http.ResponseWriter, r *http.Request, moderating bool) {
	path := configuredPath()
	if path == "" {
		fail(w, 503, "Guestbook is not configured yet.")
		return
	}
	unauthorized := "Please sign in before deleting a message."
	forbidden := "You do not have permission to delete this message."
	failed := "Unable to delete the message."
	status := "deleted"
	if moderating {
		unauthorized = "Please sign in before moderating messages."
		forbidden = "You do not have permission to moderate this message."
		failed = "Unable to update the message status."
		var body map[string]any
		err := httpx.Decode(w, r, &body)
		status, _ = body["status"].(string)
		if err != nil || !validStatus(status) {
			fail(w, 400, "Invalid moderation status.")
			return
		}
	}
	v, c := authenticate(r)
	if !v.IsAuthenticated {
		fail(w, 401, unauthorized)
		return
	}
	if moderating && !v.CanModerate {
		fail(w, 403, forbidden)
		return
	}
	id := r.PathValue("id")
	if !firebase.ValidKey(id) {
		fail(w, 404, "Message not found.")
		return
	}
	var m messageRecord
	notFound := errors.New("Message not found.")
	denied := errors.New(forbidden)
	_, err := firebase.Transaction(r.Context(), path+"/"+id, func(raw json.RawMessage) (any, bool, error) {
		var record map[string]any
		if json.Unmarshal(raw, &record) != nil || record == nil {
			return nil, false, notFound
		}
		authorUID, _ := record["uid"].(string)
		if !v.canDelete(ownsMessage(authorUID, c.Subject)) {
			return nil, false, denied
		}
		now := time.Now().UnixMilli()
		record["status"], record["is_show"] = status, status == "published"
		record["updatedAt"], record["updated_at"] = float64(now), iso(now)
		record["deletedAt"], record["deleted_at"] = nil, nil
		if status == "deleted" {
			record["deletedAt"], record["deleted_at"] = record["updatedAt"], record["updated_at"]
		}
		m = normalize(id, record)
		return record, true, nil
	})
	switch err {
	case notFound:
		fail(w, 404, notFound.Error())
	case denied:
		fail(w, 403, forbidden)
	case nil:
		respond(w, 200, m, v, c.Subject)
	default:
		fail(w, 500, failed)
	}
}
