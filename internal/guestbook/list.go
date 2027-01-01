package guestbook

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"feishu-nextjs-blog/internal/firebase"
	"feishu-nextjs-blog/internal/httpx"
)

type page struct {
	Configured bool            `json:"configured"`
	HasMore    bool            `json:"hasMore"`
	Messages   []publicMessage `json:"messages"`
	NextCursor *string         `json:"nextCursor"`
	Viewer     viewer          `json:"viewer"`
}

func configuredPath() string {
	if !firebase.Configured() {
		return ""
	}
	return strings.Trim(httpx.Env("NEXT_PUBLIC_FIREBASE_CHAT_DB"), "/")
}

func List(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	path := configuredPath()
	p := page{Configured: path != "", Messages: []publicMessage{}}
	if p.Configured {
		v, c := authenticate(r)
		p.Viewer = v
		query := r.URL.Query()
		limit := 20
		if values := query["limit"]; len(values) == 1 {
			if n, err := strconv.Atoi(strings.TrimSpace(values[0])); err == nil && n != 0 {
				limit = min(max(1, n), 50)
			}
		}
		var boundary *cursor
		if values := query["cursor"]; len(values) == 1 {
			boundary = decodeCursor(values[0])
		}
		records, err := p.load(r.Context(), path, limit, boundary)
		if err != nil {
			fail(w, 500, "Guestbook request failed.")
			return
		}
		for _, m := range records {
			p.Messages = append(p.Messages, m.public(v, c.Subject))
		}
	}
	httpx.JSON(w, 200, p)
}

func (p *page) load(ctx context.Context, path string, limit int, boundary *cursor) ([]messageRecord, error) {
	var messages []messageRecord
	batchSize := min(max(limit*3, 30), 120)
	seen := make(map[string]bool)
	compare := compareMessages()
	more := false
	for range 5 {
		size := batchSize
		query := url.Values{"orderBy": {`"created_at"`}}
		if boundary != nil {
			size++
			end, _ := json.Marshal(boundary.Created)
			query.Set("endAt", string(end))
		}
		query.Set("limitToLast", strconv.Itoa(size))
		var data any
		err := firebase.Query(ctx, path, query, &data)
		unindexed := err != nil && strings.Contains(err.Error(), "Index not defined") && strings.Contains(err.Error(), "created_at")
		if unindexed {
			err = firebase.Read(ctx, path, &data)
		}
		if err != nil {
			return nil, err
		}

		batch := []messageRecord{}
		for key, value := range firebase.Children(data) {
			if record, ok := value.(map[string]any); ok {
				m := normalize(key, record)
				if boundary == nil || compare(m.cursor, *boundary) < 0 {
					batch = append(batch, m)
				}
			}
		}
		if len(batch) == 0 {
			break
		}
		slices.SortFunc(batch, func(a, b messageRecord) int { return compare(a.cursor, b.cursor) })
		oldest := batch[0].cursor
		boundary = &oldest
		exhausted := unindexed || len(batch) < batchSize
		visible := slices.DeleteFunc(batch, func(m messageRecord) bool { return !m.Visible || seen[m.ID] })
		remaining := limit - len(messages)
		more = more || !exhausted || len(visible) > remaining
		selected := visible[max(0, len(visible)-remaining):]
		for _, m := range selected {
			seen[m.ID] = true
		}
		messages = append(selected, messages...)
		if exhausted || len(messages) == limit {
			break
		}
	}
	if more && len(messages) > 0 {
		cursor := messages[0].encode()
		p.HasMore, p.NextCursor = true, &cursor
	}
	return messages, nil
}
