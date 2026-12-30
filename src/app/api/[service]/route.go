package route

import (
	"net/http"

	"feishu-nextjs-blog/internal/api"
)

func GET(w http.ResponseWriter, r *http.Request)     { api.Public(w, r) }
func POST(w http.ResponseWriter, r *http.Request)    { api.Public(w, r) }
func OPTIONS(w http.ResponseWriter, r *http.Request) { api.Public(w, r) }
func PUT(w http.ResponseWriter, r *http.Request)     { api.Public(w, r) }
func PATCH(w http.ResponseWriter, r *http.Request)   { api.Public(w, r) }
func DELETE(w http.ResponseWriter, r *http.Request)  { api.Public(w, r) }
