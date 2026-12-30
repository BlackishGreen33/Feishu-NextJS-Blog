package blog

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"unicode/utf16"

	"feishu-nextjs-blog/internal/httpx"
)

func normalize(text string) string { return strings.ToLower(strings.Join(strings.Fields(text), " ")) }

func Entry(article Article) SearchEntry {
	names := make([]string, len(article.Tags))
	for i, t := range article.Tags {
		names[i] = t.Name
	}
	body := PlainText(article.Content)
	return SearchEntry{Summary: article.Summary, TagNames: names, BodyText: body,
		SearchableText: normalize(strings.Join([]string{article.Title, article.Summary.Summary, strings.Join(names, " "), body}, " "))}
}

func excerpt(source string, terms []string) string {
	lower := strings.ToLower(source)
	for _, term := range terms {
		index := strings.Index(lower, term)
		if index < 0 {
			continue
		}
		units := utf16.Encode([]rune(source))
		start := max(0, len(utf16.Encode([]rune(lower[:index])))-60)
		end := min(len(units), start+160)
		text := strings.TrimSpace(string(utf16.Decode(units[start:end])))
		if start > 0 {
			text = "..." + text
		}
		if end < len(units) {
			text += "..."
		}
		return text
	}
	return ""
}

func score(entry SearchEntry, terms []string) int {
	fields := []string{normalize(entry.Title), normalize(strings.Join(entry.TagNames, " ")), normalize(entry.Summary.Summary), normalize(entry.BodyText)}
	weights := [...]int{80, 50, 30, 10}
	total := 0
	for _, term := range terms {
		points := 0
		for i, text := range fields {
			if strings.Contains(text, term) {
				points += weights[i]
			}
		}
		if points == 0 {
			return 0
		}
		total += points
	}
	return total
}

func (s *Store) published(ctx context.Context) ([]Summary, error) {
	var index Index
	raw, err := s.Read(ctx, "index.json", &index)
	if err != nil {
		return nil, err
	}
	if raw == nil {
		return nil, errors.New("missing synced blog index")
	}
	posts := slices.DeleteFunc(index.Articles, func(a Summary) bool { return a.Draft })
	slices.SortStableFunc(posts, byDate)
	return posts, nil
}

func (s *Store) filter(ctx context.Context, posts []Summary, search, tag string, featured bool) ([]Summary, error) {
	terms := strings.Fields(strings.ToLower(search))
	tag = strings.ToLower(strings.TrimSpace(tag))
	entries := map[string]SearchEntry{}
	if len(terms) > 0 {
		var index SearchIndex
		if _, err := s.Read(ctx, "search-index.json", &index); err != nil {
			return nil, err
		}
		for _, e := range index.Articles {
			entries[e.Slug] = e
		}
	}
	hits := make([]Summary, 0, len(posts))
	scores := map[string]int{}
	for _, a := range posts {
		if featured && !a.Featured || tag != "" && !slices.ContainsFunc(a.Tags, func(t Tag) bool { return t.Slug == tag }) {
			continue
		}
		if len(terms) > 0 {
			e, ok := entries[a.Slug]
			if !ok || e.SourceNodeToken != a.SourceNodeToken || e.Draft {
				e = Entry(Article{Summary: a})
			}
			points := score(e, terms)
			if points == 0 {
				continue
			}
			scores[a.Slug] = points
			a.MatchedExcerpt = excerpt(e.BodyText, terms)
			if a.MatchedExcerpt == "" {
				a.MatchedExcerpt = excerpt(a.Summary, terms)
			}
		}
		hits = append(hits, a)
	}
	if len(terms) > 0 {
		slices.SortStableFunc(hits, func(a, b Summary) int { return scores[b.Slug] - scores[a.Slug] })
	}
	return hits, nil
}

func Context(ctx context.Context, prompt, slug string) ([]Summary, *Article, error) {
	store, err := Open()
	if err != nil {
		return nil, nil, err
	}
	posts, err := store.published(ctx)
	if err != nil {
		return nil, nil, err
	}
	related, err := store.filter(ctx, posts, prompt, "", false)
	if err != nil {
		return nil, nil, err
	}
	if len(related) == 0 {
		related = posts
	}
	related = related[:min(3, len(related))]
	for _, post := range posts {
		if slug != "" && post.Slug == slug {
			article, _, err := store.ReadArticle(ctx, slug, post.SourceNodeToken)
			if article != nil && article.Draft {
				article = nil
			}
			return related, article, err
		}
	}
	return related, nil, nil
}

func List(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "public, s-maxage=60, stale-while-revalidate=300")
	data, err := list(r)
	if err != nil {
		httpx.JSON(w, 500, map[string]any{"status": false, "error": "Failed to read blog index"})
		return
	}
	httpx.JSON(w, 200, map[string]any{"status": true, "data": data})
}

func list(r *http.Request) (map[string]any, error) {
	q := r.URL.Query()
	positive := func(key string, def int) int {
		n, err := strconv.Atoi(strings.TrimSpace(strings.Join(q[key], ",")))
		if err != nil || n <= 0 {
			return def
		}
		return n
	}
	s, err := Open()
	if err != nil {
		return nil, err
	}
	posts, err := s.published(r.Context())
	if err != nil {
		return nil, err
	}
	filtered, err := s.filter(r.Context(), posts, strings.Join(q["search"], ","), strings.Join(q["tag"], ","), len(q["featured"]) == 1 && q.Get("featured") == "true")
	if err != nil {
		return nil, err
	}
	perPage := positive("per_page", 9)
	total := len(filtered)
	pages := 1 + max(0, total-1)/perPage
	page := min(positive("page", 1), pages)
	start := (page - 1) * perPage
	featured := []Summary{}
	limit := positive("featured_limit", 4)
	for _, post := range posts {
		if post.Featured {
			featured = append(featured, post)
		}
		if len(featured) == limit {
			break
		}
	}
	return map[string]any{"total_pages": pages, "total_posts": total, "per_page": perPage, "page": page, "posts": filtered[start : start+min(total-start, perPage)], "featured_posts": featured}, nil
}
