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
	Configured bool      `json:"configured"`
	HasMore    bool      `json:"hasMore"`
	Messages   []message `json:"messages"`
	NextCursor *string   `json:"nextCursor"`
	Viewer     viewer    `json:"viewer"`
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
	p := page{Configured: path != "", Messages: []message{}}
	if p.Configured {
		p.Viewer, _ = authenticate(r)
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
		if err := p.load(r.Context(), path, limit, boundary); err != nil {
			fail(w, 500, "Guestbook request failed.")
			return
		}
	}
	httpx.JSON(w, 200, p)
}

func (p *page) load(ctx context.Context, path string, limit int, boundary *cursor) error {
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
			return err
		}

		batch := []message{}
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
		slices.SortFunc(batch, func(a, b message) int { return compare(a.cursor, b.cursor) })
		oldest := batch[0].cursor
		boundary = &oldest
		exhausted := unindexed || len(batch) < batchSize
		visible := slices.DeleteFunc(batch, func(m message) bool { return !m.Visible || seen[m.ID] })
		remaining := limit - len(p.Messages)
		more = more || !exhausted || len(visible) > remaining
		selected := visible[max(0, len(visible)-remaining):]
		for _, m := range selected {
			seen[m.ID] = true
		}
		p.Messages = append(selected, p.Messages...)
		if exhausted || len(p.Messages) == limit {
			break
		}
	}
	if more && len(p.Messages) > 0 {
		cursor := p.Messages[0].encode()
		p.HasMore, p.NextCursor = true, &cursor
	}
	return nil
}
