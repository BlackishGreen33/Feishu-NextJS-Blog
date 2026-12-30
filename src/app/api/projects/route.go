package route

import (
	"net/http"

	"feishu-nextjs-blog/internal/firebase"
	"feishu-nextjs-blog/internal/httpx"
)

func GET(w http.ResponseWriter, r *http.Request) {
	projects, err := firebase.Projects(r.Context())
	if err != nil {
		httpx.JSON(w, 200, map[string]any{"status": false, "error": err.Error()})
		return
	}
	httpx.JSON(w, 200, map[string]any{"status": true, "data": projects})
}
