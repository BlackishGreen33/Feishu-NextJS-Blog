package services

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"

	"github.com/microcosm-cc/bluemonday"

	"feishu-nextjs-blog/internal/httpx"
)

const devtoUsername = ""

var commentPolicy = func() *bluemonday.Policy {
	p := bluemonday.NewPolicy()
	p.AllowElements("a", "blockquote", "br", "code", "del", "em", "li", "ol", "p", "pre", "strong", "ul")
	p.AllowAttrs("href").OnElements("a")
	p.AllowRelativeURLs(true).AllowURLSchemes("http", "https", "mailto")
	p.SkipElementsContent("iframe", "script", "style")
	return p
}()

func sanitizeComments(value any) bool {
	comments, ok := value.([]any)
	if !ok {
		return false
	}
	for _, raw := range comments {
		comment, _ := raw.(object)
		user, _ := comment["user"].(object)
		body, ok := comment["body_html"].(string)
		if !ok || !is[string](comment["id_code"]) || !is[string](comment["created_at"]) || !is[string](user["name"]) || !is[string](user["profile_image_90"]) {
			return false
		}
		if children, ok := comment["children"]; ok && !sanitizeComments(children) {
			return false
		}
		comment["body_html"] = commentPolicy.Sanitize(body)
	}
	return true
}

func Comments(w http.ResponseWriter, r *http.Request) {
	var data any = []any{}
	if devtoUsername != "" {
		id := "undefined"
		if ids, ok := r.URL.Query()["post_id"]; ok {
			id = strings.Join(ids, ",")
		}
		headers := http.Header{}
		if key := httpx.Env("DEVTO_KEY"); key != "" {
			headers.Set("Api-Key", key)
		}
		_, _, raw, err := fetch(r.Context(), "https://dev.to/api/comments/?a_id="+url.QueryEscape(id), headers, nil)
		if err != nil || json.Unmarshal(raw, &data) != nil || !sanitizeComments(data) {
			cached(w, object{"status": false, "error": object{}})
			return
		}
	}
	cached(w, object{"status": true, "data": data})
}
