package firebase

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"maps"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
)

type Project struct {
	Title       string `json:"title"`
	Slug        string `json:"slug"`
	Description string `json:"description"`
	Image       string `json:"image"`
	LinkDemo    string `json:"link_demo"`
	LinkGithub  string `json:"link_github"`
	Stacks      string `json:"stacks"`
	Content     string `json:"content"`
	IsShow      bool   `json:"is_show"`
	IsFeatured  bool   `json:"is_featured"`
	UpdatedAt   string `json:"updated_at"`
}

// RTDB returns a JSON array for dense integer keys.
func Children(value any) map[string]any {
	switch value := value.(type) {
	case map[string]any:
		return value
	case []any:
		result := make(map[string]any, len(value))
		for i, v := range value {
			result[strconv.Itoa(i)] = v
		}
		return result
	}
	return nil
}

func Date(value string) time.Time {
	for _, layout := range []string{time.RFC3339Nano, time.DateOnly, time.DateTime, "2006-01-02T15:04:05", time.RFC1123} {
		if t, err := time.Parse(layout, value); err == nil {
			return t
		}
	}
	return time.Time{}
}

func Projects(ctx context.Context) ([]Project, error) {
	projects := []Project{}
	if databaseURL() == "" {
		return projects, nil
	}
	var value any
	db := public
	if Configured() {
		db = admin
	}
	if _, err := db.request(ctx, http.MethodGet, "projects", nil, nil, &value, nil); err != nil {
		return nil, err
	}
	entries := Children(value)
	keys := slices.Sorted(maps.Keys(entries))
	if _, ok := value.([]any); ok {
		slices.SortFunc(keys, func(a, b string) int {
			i, _ := strconv.Atoi(a)
			j, _ := strconv.Atoi(b)
			return cmp.Compare(i, j)
		})
	}
	for _, key := range keys {
		record, _ := entries[key].(map[string]any)
		text := func(k string) string { v, _ := record[k].(string); return v }
		if text("title") == "" || text("slug") == "" || record["is_show"] == false {
			continue
		}
		stacks := text("stacks")
		switch v := record["stacks"].(type) {
		case string:
		case []any:
			b, err := json.Marshal(v)
			if err != nil {
				return nil, err
			}
			stacks = string(b)
		default:
			stacks = "[]"
		}
		updated, ok := record["updated_at"].(string)
		if !ok {
			updated = "1970-01-01T00:00:00.000Z"
		}
		projects = append(projects, Project{
			Title: text("title"), Slug: text("slug"), Description: text("description"), Image: text("image"),
			LinkDemo: text("link_demo"), LinkGithub: text("link_github"), Content: text("content"),
			Stacks: stacks, IsShow: true, IsFeatured: record["is_featured"] == true, UpdatedAt: updated,
		})
	}
	slices.SortStableFunc(projects, func(a, b Project) int {
		if a.IsFeatured != b.IsFeatured {
			if a.IsFeatured {
				return -1
			}
			return 1
		}
		left, right := Date(a.UpdatedAt), Date(b.UpdatedAt)
		if left.IsZero() || right.IsZero() {
			return 0
		}
		return right.Compare(left)
	})
	return projects, nil
}

func ValidKey(key string) bool {
	return key != "" && !strings.ContainsAny(key, ".#$[]/") && !strings.ContainsFunc(key, func(r rune) bool { return r < 32 || r == 127 })
}

func viewCount(value any) float64 {
	if count, ok := value.(float64); ok {
		return count
	}
	record, _ := value.(map[string]any)
	count, _ := record["views"].(float64)
	return count
}

func Views(ctx context.Context, slug string, increment bool) (float64, error) {
	if databaseURL() == "" {
		return 0, nil
	}
	if !ValidKey(slug) {
		return 0, errors.New("Invalid Firebase key")
	}
	path := "contentmeta/" + slug
	if !increment {
		var data any
		_, err := public.request(ctx, http.MethodGet, path, nil, nil, &data, nil)
		return viewCount(data), err
	}
	var count float64
	_, err := public.transaction(ctx, path, func(raw json.RawMessage) (any, bool, error) {
		var current any
		if err := json.Unmarshal(raw, &current); err != nil {
			return nil, false, err
		}
		record := Children(current)
		if record == nil {
			record = map[string]any{}
		}
		count = viewCount(current) + 1
		record["slug"], record["views"] = slug, count
		return record, true, nil
	})
	return count, err
}
