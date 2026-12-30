package route

import (
	"net/http"

	"feishu-nextjs-blog/internal/services"
)

func GET(w http.ResponseWriter, r *http.Request) {
	services.AvailableDevices(w, r)
}
