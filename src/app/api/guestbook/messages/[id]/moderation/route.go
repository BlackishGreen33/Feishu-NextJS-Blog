package route

import (
	"net/http"

	"feishu-nextjs-blog/internal/guestbook"
)

func PATCH(w http.ResponseWriter, r *http.Request) { guestbook.Moderate(w, r) }
