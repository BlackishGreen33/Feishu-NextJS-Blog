package ai

import (
	"cmp"
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"

	"feishu-nextjs-blog/internal/blog"
	"feishu-nextjs-blog/internal/httpx"
)

//go:embed site.json
var siteJSON []byte

type site struct {
	Name, Title, Description, Language string
	Pages                              map[string][2]string
}

var catalog struct {
	DefaultLocale string
	Locales       map[string]site
}

func init() {
	if err := json.Unmarshal(siteJSON, &catalog); err != nil {
		panic(err)
	}
}

func tags(tags []blog.Tag) string {
	names := make([]string, len(tags))
	for i, tag := range tags {
		names[i] = tag.Name
	}
	return cmp.Or(strings.Join(names, ", "), "none")
}

func siteContext(ctx context.Context, prompt, locale, path string) (string, error) {
	if _, ok := catalog.Locales[locale]; !ok {
		locale = catalog.DefaultLocale
	}
	site := catalog.Locales[locale]
	if i := strings.IndexAny(path, "#?"); i >= 0 {
		path = path[:i]
	}
	if path == "" || path == "/"+locale {
		path = "/"
	} else if strings.HasPrefix(path, "/"+locale+"/") {
		path = strings.TrimPrefix(path, "/"+locale)
	}
	slug := ""
	if strings.HasPrefix(path, "/blog/") {
		slug = strings.TrimPrefix(path, "/blog/")
	}
	related, current, err := blog.Context(ctx, prompt, slug)
	if err != nil {
		return "", err
	}
	lines := []string{
		"Site URL: " + cmp.Or(httpx.Env("NEXT_PUBLIC_SITE_URL"), httpx.Env("SITE_URL"), "http://localhost:3000"),
		"Site name: " + site.Name,
		"Site title: " + site.Title,
		"Site description: " + site.Description,
		"Locale: " + locale,
		"Available top-level pages: /, /dashboard, /projects, /blog, /learn, /about, /contact, /guestbook, /playground",
		"Current page path: " + path,
	}
	if page, ok := site.Pages[path]; ok {
		lines = append(lines, "Current page title: "+page[0], "Current page description: "+page[1])
	}
	if current != nil {
		lines = append(lines, "Current article title: "+current.Title,
			"Current article summary: "+current.Summary.Summary,
			"Current article tags: "+tags(current.Tags),
			"Current article content excerpt: "+blog.Summarize(current.Content, 1200))
	}
	if len(related) > 0 {
		lines = append(lines, "Relevant site articles:")
		for _, a := range related {
			lines = append(lines, fmt.Sprintf("- %s | path: /blog/%s | publishedAt: %s | tags: %s | summary: %s", a.Title, a.Slug, a.PublishedAt, tags(a.Tags), a.Summary))
		}
	}
	lines = append(lines, "Answering rules:",
		"- Reply in "+site.Language+" unless the user clearly asks for another language.",
		"- When referring to site content, prefer the context above.",
		"- If the context does not support a claim, say you do not know.",
		"- When helpful, mention relevant page paths such as /about or /blog.")
	return strings.Join(lines, "\n"), nil
}
