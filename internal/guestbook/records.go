package guestbook

import (
	"cmp"
	"encoding/base64"
	"encoding/json"
	"time"

	"feishu-nextjs-blog/internal/firebase"
	"golang.org/x/text/collate"
	"golang.org/x/text/language"
)

const profileImage = "https://avatars.githubusercontent.com/u/103036558?v=4"

type cursor struct {
	Created string `json:"created_at"`
	ID      string `json:"id"`
}

type message struct {
	cursor
	CreatedAt int64   `json:"createdAt"`
	Updated   string  `json:"updated_at"`
	UpdatedAt int64   `json:"updatedAt"`
	Deleted   *string `json:"deleted_at"`
	DeletedAt *int64  `json:"deletedAt"`
	UID       string  `json:"uid"`
	Name      string  `json:"name"`
	Email     string  `json:"email"`
	Image     string  `json:"image"`
	Message   string  `json:"message"`
	Status    string  `json:"status"`
	Visible   bool    `json:"is_show"`
}

func iso(ms int64) string { return time.UnixMilli(ms).UTC().Format("2006-01-02T15:04:05.000Z") }

func dates(date, timestamp any, defaultMs int64) (string, int64) {
	if date == nil {
		date = timestamp
	}
	ms := defaultMs
	switch v := date.(type) {
	case nil:
	case float64:
		ms = int64(v)
	case string:
		if t := firebase.Date(v); !t.IsZero() {
			ms = t.UnixMilli()
		} else {
			ms = 0
		}
	default:
		ms = 0
	}
	if n, ok := timestamp.(float64); ok {
		return iso(ms), int64(n)
	}
	return iso(ms), ms
}

func validStatus(status string) bool {
	return status == "published" || status == "hidden" || status == "deleted"
}

func normalize(key string, record map[string]any) message {
	text := func(key, def string) string {
		if s, ok := record[key].(string); ok {
			return s
		}
		return def
	}
	m := message{
		UID: text("uid", ""), Name: text("name", "Guest"), Email: text("email", ""), Image: text("image", profileImage),
		Message: text("message", ""), Status: text("status", ""),
	}
	m.ID = cmp.Or(text("id", ""), key)
	m.Created, m.CreatedAt = dates(record["created_at"], record["createdAt"], 0)
	m.Updated, m.UpdatedAt = dates(record["updated_at"], record["updatedAt"], firebase.Date(m.Created).UnixMilli())
	if text("deleted_at", "") != "" || record["deletedAt"] != nil && record["deletedAt"] != float64(0) {
		date, ms := dates(record["deleted_at"], record["deletedAt"], 0)
		m.Deleted, m.DeletedAt = &date, &ms
	}
	if !validStatus(m.Status) {
		switch {
		case record["is_show"] == false:
			m.Status = "hidden"
		case m.Deleted != nil:
			m.Status = "deleted"
		default:
			m.Status = "published"
		}
	}
	m.Visible = m.Status == "published"
	return m
}

func decodeCursor(value string) *cursor {
	b, err := base64.RawURLEncoding.DecodeString(value)
	var c cursor
	if err != nil || json.Unmarshal(b, &c) != nil || c.Created == "" || c.ID == "" {
		return nil
	}
	return &c
}

func (c cursor) encode() string {
	b, _ := json.Marshal(c)
	return base64.RawURLEncoding.EncodeToString(b)
}

func compareMessages() func(a, b cursor) int {
	// Match the existing localeCompare ordering for mixed-case Firebase IDs.
	collator := collate.New(language.English)
	return func(a, b cursor) int {
		if a.Created != b.Created {
			return cmp.Compare(a.Created, b.Created)
		}
		return collator.CompareString(a.ID, b.ID)
	}
}
