package route

import (
	"net/http"

	"feishu-nextjs-blog/internal/guestbook"
)

func DELETE(w http.ResponseWriter, r *http.Request) { guestbook.Delete(w, r) }
