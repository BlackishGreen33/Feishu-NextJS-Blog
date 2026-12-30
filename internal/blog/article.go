package blog

import (
	"encoding/json"
	"errors"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf16"
)

type Tag struct {
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type Summary struct {
	ID                 string  `json:"id"`
	Slug               string  `json:"slug"`
	Title              string  `json:"title"`
	Summary            string  `json:"summary"`
	MatchedExcerpt     string  `json:"matchedExcerpt,omitempty"`
	Cover              *string `json:"cover"`
	PublishedAt        string  `json:"publishedAt"`
	UpdatedAt          string  `json:"updatedAt"`
	Tags               []Tag   `json:"tags"`
	Featured           bool    `json:"featured"`
	Draft              bool    `json:"draft"`
	ReadingTimeMinutes float64 `json:"readingTimeMinutes"`
	SourceNodeToken    string  `json:"sourceNodeToken"`
	SourceDocumentID   string  `json:"sourceDocumentId"`
}

type Article struct {
	Summary
	Content       string `json:"content"`
	ContentFormat string `json:"contentFormat"`
}

type Redirect struct {
	SourceNodeToken string `json:"sourceNodeToken"`
	TargetSlug      string `json:"targetSlug"`
}

type Index struct {
	GeneratedAt string              `json:"generatedAt"`
	Source      string              `json:"source"`
	Articles    []Summary           `json:"articles"`
	Redirects   map[string]Redirect `json:"redirects,omitempty"`
}

type SearchEntry struct {
	Summary
	TagNames       []string `json:"tagNames"`
	BodyText       string   `json:"bodyText"`
	SearchableText string   `json:"searchableText"`
}
type SearchIndex struct {
	GeneratedAt string        `json:"generatedAt"`
	Source      string        `json:"source"`
	Articles    []SearchEntry `json:"articles"`
}

func Sort(articles []Article) {
	slices.SortStableFunc(articles, func(a, b Article) int { return byDate(a.Summary, b.Summary) })
}
func byDate(a, b Summary) int {
	left, _ := time.Parse(time.RFC3339Nano, a.PublishedAt)
	right, _ := time.Parse(time.RFC3339Nano, b.PublishedAt)
	return right.Compare(left)
}

var (
	fenced  = regexp.MustCompile("(?s)```.*?```")
	colored = regexp.MustCompile(`(?is)<pre><code\b([^>]*\bdata-feishu-code-background="[^"]*"[^>]*)>(.*?)</code></pre>`)
	inline  = regexp.MustCompile("`([^`]+)`")
	image   = regexp.MustCompile(`!\[[^\]]*\]\([^)]+\)`)
	link    = regexp.MustCompile(`\[([^\]]+)\]\([^)]+\)`)
	markup  = regexp.MustCompile(`<[^>]+>|[#>*_~-]`)
)

func PlainText(markdown string) string {
	text := fenced.ReplaceAllString(markdown, " ")
	text = colored.ReplaceAllStringFunc(text, func(code string) string {
		match := colored.FindStringSubmatch(code)
		if !strings.Contains(match[1], `data-feishu-code-searchable="true"`) {
			return " "
		}
		return strings.NewReplacer("&#10;", "\n", "&#13;", "\r", "&#124;", "|").Replace(match[2])
	})
	text = inline.ReplaceAllString(text, "$1")
	text = image.ReplaceAllString(text, " ")
	text = link.ReplaceAllString(text, "$1")
	return strings.Join(strings.Fields(markup.ReplaceAllString(text, " ")), " ")
}

func Summarize(markdown string, limit int) string {
	text := PlainText(markdown)
	units := utf16.Encode([]rune(text))
	if len(units) <= limit {
		return text
	}
	return strings.TrimSpace(string(utf16.Decode(units[:limit]))) + "..."
}

// Preserve extension fields when a renamed article changes links in an older artifact.
func (a Article) WithContent(original []byte) (any, error) {
	if original == nil {
		return nil, errors.New("missing original article")
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(original, &fields); err != nil {
		return nil, err
	}
	fields["content"], _ = json.Marshal(a.Content)
	return fields, nil
}
