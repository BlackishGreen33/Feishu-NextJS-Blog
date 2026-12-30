package publish

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"

	"feishu-nextjs-blog/internal/blog"
	"feishu-nextjs-blog/internal/docx"
	"feishu-nextjs-blog/internal/feishu"
)

// Existing version 2 articles already carry UTF-16 code background ranges.
const contentVersion = 2
const defaultCover = "/images/blog-cover-personal.svg"
const dateFormat = "2006-01-02T15:04:05.000Z"

var (
	separators = regexp.MustCompile(`[^a-z0-9一-龥]+`)
	hidden     = regexp.MustCompile(`(?i)\[(hide|隐藏)\]`)
	heading    = regexp.MustCompile(`^#\s+(.+?)\n+`)
	link       = regexp.MustCompile(`(?:\]\(|href="|src=")[^)\s"?#]+`)
)

func slugify(value string) string {
	lower := strings.ToLower(strings.NewReplacer("’", "", "'", "").Replace(value))
	return strings.Trim(separators.ReplaceAllString(lower, "-"), "-")
}

func isoDate(input string) string {
	s := strings.TrimSpace(input)
	if n, err := strconv.ParseInt(s, 10, 64); err == nil && n >= 0 {
		t := time.UnixMilli(n)
		if n <= 1e12 {
			t = time.Unix(n, 0)
		}
		if t.Year() <= 9999 {
			return t.UTC().Format(dateFormat)
		}
	}
	for _, layout := range []string{time.RFC3339Nano, time.DateOnly, time.DateTime, "2006-01-02T15:04:05", "2006/01/02"} {
		if t, err := time.Parse(layout, s); err == nil {
			return t.UTC().Format(dateFormat)
		}
	}
	return time.Now().UTC().Format(dateFormat)
}

func flag(v any) bool {
	switch x := v.(type) {
	case bool:
		return x
	case string:
		switch strings.ToLower(x) {
		case "true", "1", "yes", "y", "on":
			return true
		}
	}
	return false
}

func tags(v any) []blog.Tag {
	names := []string{}
	switch val := v.(type) {
	case []any:
		for _, n := range val {
			names = append(names, fmt.Sprint(n))
		}
	case string:
		names = strings.Split(val, ",")
	}
	result := make([]blog.Tag, 0, len(names))
	for _, name := range names {
		if trimmed := strings.TrimSpace(name); trimmed != "" {
			result = append(result, blog.Tag{Name: trimmed, Slug: slugify(trimmed)})
		}
	}
	return result
}

func stripTitle(markdown, title string) string {
	m := heading.FindStringSubmatch(markdown)
	if m != nil && strings.EqualFold(blog.PlainText(m[1]), blog.PlainText(title)) {
		return strings.TrimLeft(strings.TrimPrefix(markdown, m[0]), " \n\t\r")
	}
	return markdown
}

type sourceArticle struct {
	title, preferredSlug, content, summary, date string
	tags                                         []blog.Tag
	draft, featured                              bool
	files                                        map[string]docx.Asset
}

func render(ctx context.Context, c *feishu.Client, d feishu.Document) (*sourceArticle, error) {
	blocks, err := c.Blocks(ctx, d.DocumentID)
	if err != nil {
		return nil, err
	}
	result, err := docx.Render(d.DocumentID, blocks, func(id string) (string, error) { return c.UserName(ctx, id) })
	if err != nil {
		return nil, err
	}
	title := cmp.Or(d.DocumentTitle, d.Title)
	text := stripTitle(result.Markdown, title)
	meta := result.Meta
	if meta == nil {
		meta = map[string]any{}
	}
	if strings.HasPrefix(text, "---\n") {
		front, body, found := strings.Cut(text[4:], "\n---")
		if !found {
			return nil, errors.New("unterminated frontmatter")
		}
		if err := yaml.Unmarshal([]byte(front), &meta); err != nil {
			return nil, err
		}
		text = body
	}
	field := func(key string) string { v, _ := meta[key].(string); return v }
	title = cmp.Or(field("title"), title)
	date := field("date")
	if t, ok := meta["date"].(time.Time); ok {
		date = t.UTC().Format(dateFormat)
	}
	return &sourceArticle{
		title: title, preferredSlug: slugify(cmp.Or(field("slug"), title)), date: date,
		content: stripTitle(strings.TrimSpace(text), title), summary: field("summary"), tags: tags(meta["tags"]),
		featured: flag(meta["featured"]), draft: flag(meta["draft"]) || flag(meta["hide"]) || hidden.MatchString(d.Title), files: result.FileTokens,
	}, nil
}

func (raw *sourceArticle) article(d feishu.Document, slug, cover string, links map[string]string, assets map[string]string) blog.Article {
	body := substitute(raw.content, assets, links)
	words := len(strings.Fields(blog.PlainText(body)))
	cover = cmp.Or(cover, defaultCover)
	return blog.Article{Summary: blog.Summary{
		ID: d.NodeToken, Slug: slug, Title: raw.title, Summary: cmp.Or(raw.summary, blog.Summarize(body, 140)), Cover: &cover,
		PublishedAt: isoDate(cmp.Or(raw.date, d.CreatedAt, d.UpdatedAt)), UpdatedAt: isoDate(cmp.Or(d.UpdatedAt, raw.date, d.CreatedAt)),
		Tags: raw.tags, Featured: raw.featured, Draft: raw.draft, ReadingTimeMinutes: float64(max(1, (words+219)/220)),
		SourceNodeToken: d.NodeToken, SourceDocumentID: d.DocumentID,
	}, Content: body, ContentFormat: "markdown"}
}

// Match complete Markdown and HTML link targets, preserving fragments and queries.
func substitute(text string, replacements, slugs map[string]string) string {
	if len(replacements)+len(slugs) == 0 {
		return text
	}
	return link.ReplaceAllStringFunc(text, func(match string) string {
		start := strings.IndexAny(match, "(\"") + 1
		ref := match[start:]
		if url := replacements[ref]; url != "" {
			return match[:start] + url
		}
		if slug := slugs[ref]; slug != "" {
			return match[:start] + "/blog/" + slug
		}
		return match
	})
}
