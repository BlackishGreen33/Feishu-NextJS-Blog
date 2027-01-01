package guestbook

import (
	"cmp"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"net/mail"
	"strings"
	"time"

	"feishu-nextjs-blog/internal/firebase"
	"golang.org/x/text/collate"
	"golang.org/x/text/language"
)

const profileImage = "https://avatars.githubusercontent.com/u/103036558?v=4"

//go:embed site-contact.json
var siteContactJSON []byte

var siteContactEmail = parseSiteContactEmail(siteContactJSON)

func parseSiteContactEmail(data []byte) string {
	var contact struct {
		Email string `json:"email"`
	}
	if err := json.Unmarshal(data, &contact); err != nil {
		panic(err)
	}
	return strings.TrimSpace(contact.Email)
}

type cursor struct {
	Created string `json:"created_at"`
	ID      string `json:"id"`
}

type messageRecord struct {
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

type publicMessage struct {
	ID           string `json:"id"`
	Created      string `json:"created_at"`
	Name         string `json:"name"`
	Image        string `json:"image"`
	Message      string `json:"message"`
	IsSiteOwner  bool   `json:"isSiteOwner"`
	IsOwnMessage bool   `json:"isOwnMessage"`
	CanDelete    bool   `json:"canDelete"`
}

func (m messageRecord) public(v viewer, viewerUID string) publicMessage {
	name := strings.TrimSpace(m.Name)
	_, mailboxErr := mail.ParseAddress(name)
	// Older writes used the email account name when the provider supplied no display name.
	emailName, _, hasDomain := strings.Cut(m.Email, "@")
	if name == "" || mailboxErr == nil || name == m.UID || strings.EqualFold(name, m.Email) ||
		(hasDomain && strings.EqualFold(name, emailName)) {
		name = "Guest"
	}
	own := ownsMessage(m.UID, viewerUID)
	return publicMessage{
		ID: m.ID, Created: m.Created, Name: name, Image: m.Image, Message: m.Message,
		IsSiteOwner:  siteContactEmail != "" && m.Email == siteContactEmail,
		IsOwnMessage: own,
		CanDelete:    v.canDelete(own),
	}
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

func normalize(key string, record map[string]any) messageRecord {
	text := func(key, def string) string {
		if s, ok := record[key].(string); ok {
			return s
		}
		return def
	}
	m := messageRecord{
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
