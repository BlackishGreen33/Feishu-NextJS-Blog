package route

import (
	"net/http"

	"feishu-nextjs-blog/internal/services"
)

func POST(w http.ResponseWriter, r *http.Request) {
	services.Contact(w, r)
}
