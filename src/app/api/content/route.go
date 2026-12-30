package route

import (
	"net/http"

	"feishu-nextjs-blog/internal/learn"
)

func GET(w http.ResponseWriter, r *http.Request) { learn.Serve(w, r, "category") }
