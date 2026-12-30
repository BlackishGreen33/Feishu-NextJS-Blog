package api

import (
	"net/http"
	"strings"

	"feishu-nextjs-blog/internal/blog"
	"feishu-nextjs-blog/internal/firebase"
	"feishu-nextjs-blog/internal/httpx"
	"feishu-nextjs-blog/internal/learn"
	"feishu-nextjs-blog/internal/services"
)

// Vercel packages each route.go as a function. Share one for the public endpoints.
var endpoints = map[string]struct{ get, post http.HandlerFunc }{
	"available-devices": {get: services.AvailableDevices},
	"blog":              {get: blog.List},
	"comments":          {get: services.Comments},
	"contact":           {post: services.Contact},
	"content":           {get: func(w http.ResponseWriter, r *http.Request) { learn.Serve(w, r, "category") }},
	"github":            {get: services.GitHub},
	"learn":             {get: func(w http.ResponseWriter, r *http.Request) { learn.Serve(w, r, "slug") }},
	"logo":              {get: services.Logo},
	"now-playing":       {get: services.NowPlaying},
	"projects":          {get: projects},
	"read-stats":        {get: services.ReadStats},
	"views":             {get: views, post: views},
}

func Public(w http.ResponseWriter, r *http.Request) {
	endpoint, ok := endpoints[r.PathValue("service")]
	if !ok {
		http.NotFound(w, r)
		return
	}
	var handler http.HandlerFunc
	switch r.Method {
	case http.MethodGet, http.MethodHead:
		handler = endpoint.get
	case http.MethodPost:
		handler = endpoint.post
	case http.MethodOptions:
		allow := "OPTIONS"
		if endpoint.get != nil {
			allow = "GET, HEAD, " + allow
		}
		if endpoint.post != nil {
			allow += ", POST"
		}
		w.Header().Set("Allow", allow)
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if handler == nil {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	handler(w, r)
}

func projects(w http.ResponseWriter, r *http.Request) {
	projects, err := firebase.Projects(r.Context())
	if err != nil {
		httpx.JSON(w, 200, map[string]any{"status": false, "error": err.Error()})
		return
	}
	httpx.JSON(w, 200, map[string]any{"status": true, "data": projects})
}

func views(w http.ResponseWriter, r *http.Request) {
	increment := r.Method == http.MethodPost
	slug := "undefined"
	if values, ok := r.URL.Query()["slug"]; ok {
		slug = strings.Join(values, ",")
	}
	count, err := firebase.Views(r.Context(), slug, increment)
	if err != nil {
		message := "Failed to fetch content meta"
		if increment {
			message = "Failed to update views count"
		}
		httpx.JSON(w, 500, map[string]string{"error": message})
		return
	}
	httpx.JSON(w, 200, map[string]float64{"views": count})
}
