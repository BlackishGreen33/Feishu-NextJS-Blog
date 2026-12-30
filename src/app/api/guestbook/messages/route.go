package route

import (
	"net/http"

	"feishu-nextjs-blog/internal/guestbook"
)

func GET(w http.ResponseWriter, r *http.Request)  { guestbook.List(w, r) }
func POST(w http.ResponseWriter, r *http.Request) { guestbook.Create(w, r) }
