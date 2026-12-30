package services

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"feishu-nextjs-blog/internal/httpx"
)

type object = map[string]any

var client = &http.Client{
	Timeout: 15 * time.Second,
	CheckRedirect: func(req *http.Request, via []*http.Request) error {
		first := via[0]
		sensitive := first.Header.Get("Authorization") != "" || first.Header.Get("Api-Key") != "" || first.Method == http.MethodPost
		if len(via) >= 10 || req.URL.Scheme != "https" || (sensitive && first.URL.Host != req.URL.Host) {
			return http.ErrUseLastResponse
		}
		return nil
	},
}

func fetch(ctx context.Context, endpoint string, headers http.Header, body io.Reader) (int, http.Header, []byte, error) {
	method := http.MethodGet
	if body != nil {
		method = http.MethodPost
	}
	req, err := http.NewRequestWithContext(ctx, method, endpoint, body)
	if err != nil {
		return 0, nil, nil, err
	}
	if headers != nil {
		req.Header = headers
	}
	res, err := client.Do(req)
	if err != nil {
		return 0, nil, nil, err
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return res.StatusCode, nil, nil, errors.New("upstream failure")
	}
	const maxSize = 16 << 20
	data, err := io.ReadAll(io.LimitReader(res.Body, maxSize+1))
	if len(data) > maxSize {
		err = errors.New("upstream response too large")
	}
	return res.StatusCode, res.Header, data, err
}

func fetchObject(ctx context.Context, endpoint string, headers http.Header, body io.Reader) (object, error) {
	_, _, raw, err := fetch(ctx, endpoint, headers, body)
	if err != nil {
		return nil, err
	}
	var result object
	if json.Unmarshal(raw, &result) != nil || result == nil {
		return nil, errors.New("invalid response")
	}
	return result, nil
}

func cached(w http.ResponseWriter, data any) {
	w.Header().Set("Cache-Control", "public, s-maxage=60, stale-while-revalidate=30")
	httpx.JSON(w, 200, data)
}

func is[T any](value any) bool {
	_, ok := value.(T)
	return ok
}
