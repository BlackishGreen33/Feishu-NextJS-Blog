package feishu

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"feishu-nextjs-blog/internal/httpx"
)

const baseURL = "https://open.feishu.cn/open-apis"

type Client struct {
	appID, secret, spaceID string
	mu                     sync.Mutex
	token                  string
	expires                time.Time
}

var configured struct {
	sync.Mutex
	client *Client
}

func New() (*Client, []string) {
	var missing []string
	required := func(name string) string {
		value := httpx.Env(name)
		if value == "" {
			missing = append(missing, name)
		}
		return value
	}
	id, secret, space := required("FEISHU_APP_ID"), required("FEISHU_APP_SECRET"), required("FEISHU_SPACE_ID")
	if len(missing) > 0 {
		return nil, missing
	}
	configured.Lock()
	defer configured.Unlock()
	current := configured.client
	if current == nil || current.appID != id || current.secret != secret || current.spaceID != space {
		configured.client = &Client{appID: id, secret: secret, spaceID: space}
	}
	return configured.client, nil
}

var apiHTTP = &http.Client{
	Timeout: 30 * time.Second,
	// In particular, a 307/308 must not replay the app secret at another host.
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

var mediaHTTP = &http.Client{
	Timeout: time.Minute,
	CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if len(via) >= 10 || r.URL.Scheme != "https" {
			return http.ErrUseLastResponse
		}
		if r.URL.Host != via[0].URL.Host {
			r.Header.Del("Authorization")
		}
		r.Header.Del("Referer")
		return nil
	},
}

type object = map[string]any

func parseResponse(data []byte, status int) (object, error) {
	var payload object
	if json.Unmarshal(data, &payload) != nil || payload == nil || !optional[float64](payload, "code") || !optional[string](payload, "msg") || !optional[object](payload, "error") {
		return nil, fmt.Errorf("Feishu API error %d: invalid JSON response", status)
	}
	details, _ := payload["error"].(object)
	if !optional[string](details, "log_id", "troubleshooter") {
		return nil, errors.New("Invalid Feishu API error details")
	}
	code, hasCode := payload["code"].(float64)
	if status/100 == 2 && code == 0 {
		return payload, nil
	}
	message, _ := payload["msg"].(string)
	if message == "" {
		message = "Unknown error"
	}
	prefix := "Feishu API error"
	if status/100 != 2 {
		prefix += " " + strconv.Itoa(status)
	}
	if hasCode {
		prefix += fmt.Sprintf(": code=%g", code)
	}
	parts := []string{prefix + ": " + message}
	for _, name := range []string{"log_id", "troubleshooter"} {
		if v, ok := details[name].(string); ok && v != "" {
			parts = append(parts, name+"="+v)
		}
	}
	lower := strings.ToLower(message)
	if code == 131006 || strings.Contains(lower, "wiki space permission denied") || strings.Contains(lower, "tenant needs read permission") {
		parts = append(parts, "Grant the app access to the target Feishu wiki space before syncing. Verify the app has `wiki:wiki:readonly` and `docx:document:readonly` permissions, has been published, and has been added to the knowledge base with read/admin access.")
	}
	return payload, errors.New(strings.Join(parts, " | "))
}

func (c *Client) accessToken(ctx context.Context) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.expires.After(time.Now().Add(time.Minute)) {
		return c.token, nil
	}
	data, err := json.Marshal(map[string]string{"app_id": c.appID, "app_secret": c.secret})
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"/auth/v3/tenant_access_token/internal", bytes.NewReader(data))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := apiHTTP.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	payload, err := parseResponse(b, resp.StatusCode)
	if err != nil {
		return "", err
	}
	token, _ := payload["tenant_access_token"].(string)
	if token == "" {
		return "", errors.New("Unable to retrieve Feishu access token.")
	}
	expire, ok := payload["expire"].(float64)
	if !ok || expire <= 0 {
		return "", errors.New("Unable to retrieve Feishu token expiry.")
	}
	c.token = token
	c.expires = time.Now().Add(time.Duration(expire * float64(time.Second)))
	return token, nil
}

func (c *Client) request(ctx context.Context, method, path string, query url.Values, media bool) (object, []byte, http.Header, error) {
	client := apiHTTP
	if media {
		client = mediaHTTP
	}
	endpoint := baseURL + path
	if len(query) > 0 {
		endpoint += "?" + query.Encode()
	}
	for attempt := 0; ; attempt++ {
		token, err := c.accessToken(ctx)
		if err != nil {
			return nil, nil, nil, err
		}
		req, err := http.NewRequestWithContext(ctx, method, endpoint, nil)
		if err != nil {
			return nil, nil, nil, err
		}
		req.Header.Set("Authorization", "Bearer "+token)
		resp, err := client.Do(req)
		if err != nil {
			return nil, nil, nil, err
		}
		b, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			return nil, nil, nil, err
		}
		if media && resp.StatusCode/100 == 2 {
			return nil, b, resp.Header, nil
		}
		payload, err := parseResponse(b, resp.StatusCode)
		if err == nil {
			if !optional[object](payload, "data") {
				return nil, nil, nil, errors.New("Invalid Feishu API data")
			}
			data, _ := payload["data"].(object)
			return data, nil, nil, nil
		}
		msg, _ := payload["msg"].(string)
		msg = strings.ToLower(msg)
		limited := resp.StatusCode == 429 || (resp.StatusCode/100 == 2 && (strings.Contains(msg, "rate limit") || strings.Contains(msg, "too many requests")))
		if attempt >= 2 || !limited {
			return nil, nil, nil, err
		}
		delay := time.Duration(attempt+1) * 500 * time.Millisecond
		if seconds, e := strconv.ParseFloat(resp.Header.Get("Retry-After"), 64); e == nil && seconds > 0 && seconds < float64(math.MaxInt64)/float64(time.Second) {
			delay = time.Duration(seconds * float64(time.Second))
		}
		select {
		case <-ctx.Done():
			return nil, nil, nil, ctx.Err()
		case <-time.After(delay):
		}
	}
}

func (c *Client) get(ctx context.Context, path string, query url.Values) (object, error) {
	data, _, _, err := c.request(ctx, http.MethodGet, path, query, false)
	return data, err
}

func (c *Client) Download(ctx context.Context, token, kind string) ([]byte, string, string, error) {
	path := "/drive/v1/medias/" + url.PathEscape(token) + "/download"
	if kind == "board" {
		path = "/board/v1/whiteboards/" + url.PathEscape(token) + "/download_as_image"
	}
	_, body, headers, err := c.request(ctx, http.MethodGet, path, nil, true)
	return body, headers.Get("Content-Type"), headers.Get("Content-Disposition"), err
}
