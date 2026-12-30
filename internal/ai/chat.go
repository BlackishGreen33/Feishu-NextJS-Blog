package ai

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"feishu-nextjs-blog/internal/httpx"
)

func Chat(w http.ResponseWriter, r *http.Request) {
	var body map[string]any
	err := httpx.Decode(w, r, &body)
	prompt, _ := body["prompt"].(string)
	if err != nil || strings.TrimSpace(prompt) == "" {
		httpx.JSON(w, 400, map[string]string{"error": "Prompt is required."})
		return
	}
	locale, _ := body["locale"].(string)
	path, _ := body["currentPath"].(string)
	site, err := siteContext(r.Context(), prompt, locale, path)
	if err != nil {
		httpx.JSON(w, 500, map[string]string{"error": "Failed to read site context"})
		return
	}
	if body["stream"] != true {
		status, text := complete(r.Context(), prompt, site, nil)
		if status >= 400 {
			httpx.JSON(w, status, map[string]string{"error": text})
			return
		}
		httpx.JSON(w, 200, map[string]string{"reply": text})
		return
	}
	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache, no-transform")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(200)
	controller := http.NewResponseController(w)
	_ = controller.Flush()
	write := func(payload map[string]string) error {
		data, err := json.Marshal(payload)
		if err != nil {
			return err
		}
		if _, err = fmt.Fprintf(w, "data: %s\n\n", data); err != nil {
			return err
		}
		_ = controller.Flush()
		return nil
	}
	status, text := complete(r.Context(), prompt, site, func(chunk string) error {
		return write(map[string]string{"type": "chunk", "value": chunk})
	})
	if status >= 400 && status != 499 {
		_ = write(map[string]string{"type": "error", "message": text})
	} else {
		_ = write(map[string]string{"type": "done"})
	}
	_, _ = io.WriteString(w, "data: [DONE]\n\n")
}
