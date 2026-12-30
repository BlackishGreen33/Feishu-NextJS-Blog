package route

import (
	"net/http"

	"feishu-nextjs-blog/internal/ai"
	"feishu-nextjs-blog/internal/httpx"
)

const MaxDuration = 10

func POST(w http.ResponseWriter, r *http.Request) { ai.Chat(w, r) }

func GET(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Allow", "POST")
	httpx.JSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Method Not Allowed"})
}
