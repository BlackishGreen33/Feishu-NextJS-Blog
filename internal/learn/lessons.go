package learn

import (
	_ "embed"
	"encoding/json"
	"net/http"
	"strings"

	"feishu-nextjs-blog/internal/httpx"
)

//go:embed lessons.json
var catalog []byte
var lessons map[string][]json.RawMessage

func init() {
	if err := json.Unmarshal(catalog, &lessons); err != nil {
		panic(err)
	}
}

func Serve(w http.ResponseWriter, r *http.Request, key string) {
	values := r.URL.Query()[key]
	if len(values) != 1 || values[0] == "" || values[0] == "." || values[0] == ".." || strings.ContainsAny(values[0], "/\\\x00") {
		httpx.JSON(w, 400, map[string]string{"error": "Expected one content category segment"})
		return
	}
	list := lessons[values[0]]
	if key == "slug" {
		httpx.JSON(w, 200, map[string]int{"count": len(list)})
	} else {
		if list == nil {
			list = []json.RawMessage{}
		}
		httpx.JSON(w, 200, map[string][]json.RawMessage{"data": list})
	}
}
