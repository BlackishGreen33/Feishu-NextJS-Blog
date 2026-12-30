package services

import (
	"bytes"
	"mime"
	"mime/multipart"
	"net/http"

	"feishu-nextjs-blog/internal/httpx"
)

func Contact(w http.ResponseWriter, r *http.Request) {
	fail := func() { httpx.JSON(w, 500, object{"error": "Something went wrong!"}) }
	key := httpx.Env("CONTACT_FORM_API_KEY")
	var input object
	kind, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if key == "" || (kind != "application/json" && kind != "application/ld+json") || httpx.Decode(w, r, &input) != nil {
		fail()
		return
	}
	fields, _ := input["formData"].(object)
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	if form.WriteField("access_key", key) != nil {
		fail()
		return
	}
	for _, field := range []string{"name", "email", "message"} {
		value, _ := fields[field].(string)
		if value == "" || form.WriteField(field, value) != nil {
			fail()
			return
		}
	}
	if form.Close() != nil {
		fail()
		return
	}
	response, err := fetchObject(r.Context(), "https://api.web3forms.com/submit", http.Header{"Content-Type": {form.FormDataContentType()}}, &body)
	if err != nil {
		fail()
		return
	}
	out := object{"status": 200}
	if message, ok := response["message"]; ok {
		if !is[string](message) {
			fail()
			return
		}
		out["message"] = message
	}
	httpx.JSON(w, 200, out)
}
