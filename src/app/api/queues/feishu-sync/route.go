package route

import (
	"net/http"

	"feishu-nextjs-blog/internal/trigger"
)

const MaxDuration = 60

func GET(w http.ResponseWriter, r *http.Request)     { trigger.Queue(w, r) }
func POST(w http.ResponseWriter, r *http.Request)    { trigger.Queue(w, r) }
func PUT(w http.ResponseWriter, r *http.Request)     { trigger.Queue(w, r) }
func PATCH(w http.ResponseWriter, r *http.Request)   { trigger.Queue(w, r) }
func DELETE(w http.ResponseWriter, r *http.Request)  { trigger.Queue(w, r) }
func OPTIONS(w http.ResponseWriter, r *http.Request) { trigger.Queue(w, r) }
