package route

import (
	"net/http"

	"feishu-nextjs-blog/internal/blog"
)

func GET(w http.ResponseWriter, r *http.Request) { blog.List(w, r) }
