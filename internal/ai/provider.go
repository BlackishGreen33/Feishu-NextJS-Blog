package ai

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"feishu-nextjs-blog/internal/httpx"
	"github.com/tmaxmax/go-sse"
)

const defaultPrompt = "You are the AI assistant for this personal site. Prefer the provided site context over general knowledge. If the site context is insufficient, say so instead of guessing. Answer briefly, clearly, and in the same language as the user. Format responses in strict CommonMark for a small modal UI. Always put a space after heading markers, list markers, and blockquote markers. Prefer short paragraphs, concise bullet lists, and fenced code blocks. Do not use raw HTML, tables, or very long sections."
const emptyReply = "MiniMax 已返回成功響應，但沒有可顯示的內容。"

var thinking = regexp.MustCompile(`(?s)<think>.*?</think>`)

func visible(text string) string { return strings.TrimSpace(thinking.ReplaceAllString(text, "")) }

type message struct {
	Content json.RawMessage `json:"content"`
}

type completion struct {
	Choices []struct{ Message, Delta message }
}

func (m message) text() string {
	var s string
	if json.Unmarshal(m.Content, &s) == nil {
		return s
	}
	var parts []struct{ Type, Text string }
	if json.Unmarshal(m.Content, &parts) != nil {
		return ""
	}
	var out strings.Builder
	for _, item := range parts {
		out.WriteString(item.Text)
	}
	return strings.TrimSpace(out.String())
}

func streamReply(body io.Reader, send func(string) error) (int, string) {
	previous := ""
	sent := false
	// Dispatch an unterminated last event, as the browser adapter does.
	stream := io.MultiReader(body, strings.NewReader("\n\n"))
	for event, err := range sse.Read(stream, &sse.ReadConfig{MaxEventSize: 1 << 20}) {
		if err != nil {
			return 500, "MiniMax 流式請求失敗。"
		}
		var payload completion
		if event.Data == "[DONE]" || json.Unmarshal([]byte(event.Data), &payload) != nil || len(payload.Choices) == 0 {
			continue
		}
		next := payload.Choices[0].Delta.text()
		if next == "" {
			continue
		}
		delta := visible(strings.TrimPrefix(next, previous))
		previous = next
		if delta != "" {
			if err := send(delta); err != nil {
				return 499, "請求已取消。"
			}
			sent = true
		}
	}
	if !sent {
		return 502, emptyReply
	}
	return 200, ""
}

func complete(ctx context.Context, prompt, site string, send func(string) error) (int, string) {
	key := httpx.Env("MINIMAX_API_KEY")
	if key == "" {
		return 500, "MiniMax API 未配置，請先設定 MINIMAX_API_KEY。"
	}
	base := cmp.Or(strings.TrimSuffix(httpx.Env("MINIMAX_BASE_URL"), "/"), "https://api.minimaxi.com/v1")
	params := map[string]any{
		"model":                 cmp.Or(httpx.Env("MINIMAX_MODEL"), "MiniMax-M2.7"),
		"temperature":           0.7,
		"max_completion_tokens": 1024,
		"n":                     1,
		"reasoning_split":       true,
		"messages": []map[string]string{
			{"role": "system", "content": cmp.Or(httpx.Env("MINIMAX_SYSTEM_PROMPT"), defaultPrompt) + "\n\n" + site},
			{"role": "user", "content": strings.TrimSpace(prompt)},
		},
	}
	if send != nil {
		params["stream"] = true
	} else {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
	}
	b, err := json.Marshal(params)
	if err != nil {
		return 500, "MiniMax 請求失敗。"
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/chat/completions", bytes.NewReader(b))
	if err != nil || req.URL.Host == "" || req.URL.User != nil || (req.URL.Scheme != "https" && req.URL.Scheme != "http") {
		return 500, "Invalid MINIMAX_BASE_URL"
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+key)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return 499, "請求已取消。"
		}
		if send != nil {
			return 500, "MiniMax 流式請求失敗。"
		}
		return 500, "MiniMax 請求失敗。"
	}
	defer res.Body.Close()
	if res.StatusCode >= 400 {
		var payload struct {
			Error   struct{ Message string }
			Message string
		}
		_ = json.NewDecoder(res.Body).Decode(&payload)
		fallback := cmp.Or(http.StatusText(res.StatusCode), "MiniMax 請求失敗。")
		if send != nil {
			fallback = "MiniMax 流式請求失敗。"
		}
		return res.StatusCode, cmp.Or(payload.Error.Message, payload.Message, fallback)
	}
	if send != nil {
		if res.StatusCode == 204 || res.StatusCode == 205 {
			return 502, "MiniMax 未返回可讀取的流式內容。"
		}
		status, text := streamReply(res.Body, send)
		if ctx.Err() != nil {
			return 499, "請求已取消。"
		}
		return status, text
	}
	var payload completion
	if json.NewDecoder(res.Body).Decode(&payload) == nil && len(payload.Choices) > 0 {
		if reply := visible(payload.Choices[0].Message.text()); reply != "" {
			return 200, reply
		}
	}
	return 502, emptyReply
}
