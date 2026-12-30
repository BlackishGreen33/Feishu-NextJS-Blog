package services

import (
	"net/http"
	"strings"

	"feishu-nextjs-blog/internal/httpx"
)

var logos = map[string]struct{ url, referer string }{
	"xyzq": {"https://www.xyzq.com.cn/xysec/views/theme/img/favicon.ico", "https://www.xyzq.com.cn/"},
	"ccnu": {"https://bkimg.cdn.bcebos.com/pic/f7246b600c338744ebf8b9f8df53cef9d72a61590ab8?x-bce-process=image/resize,m_lfit,w_536,limit_1/quality,Q_70", "https://baike.baidu.com/"},
}

func Logo(w http.ResponseWriter, r *http.Request) {
	source, ok := logos[strings.Join(r.URL.Query()["key"], ",")]
	if !ok {
		httpx.JSON(w, 404, object{"error": "Logo not found"})
		return
	}
	status, h, data, err := fetch(r.Context(), source.url, http.Header{"Referer": {source.referer}, "User-Agent": {"Mozilla/5.0"}}, nil)
	if status >= 300 {
		httpx.JSON(w, status, object{"error": "Upstream failed"})
		return
	}
	if err != nil {
		httpx.JSON(w, 500, object{"error": "Failed to fetch logo"})
		return
	}
	contentType := h.Get("Content-Type")
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "public, s-maxage=86400, stale-while-revalidate=604800")
	_, _ = w.Write(data)
}
