package route

import (
	"net/http"
	"strings"

	"feishu-nextjs-blog/internal/firebase"
	"feishu-nextjs-blog/internal/httpx"
)

func GET(w http.ResponseWriter, r *http.Request)  { views(w, r, false) }
func POST(w http.ResponseWriter, r *http.Request) { views(w, r, true) }

func views(w http.ResponseWriter, r *http.Request, increment bool) {
	slug := "undefined"
	if values, ok := r.URL.Query()["slug"]; ok {
		slug = strings.Join(values, ",")
	}
	count, err := firebase.Views(r.Context(), slug, increment)
	if err != nil {
		message := "Failed to fetch content meta"
		if increment {
			message = "Failed to update views count"
		}
		httpx.JSON(w, 500, map[string]string{"error": message})
		return
	}
	httpx.JSON(w, 200, map[string]float64{"views": count})
}
