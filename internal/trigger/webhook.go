package trigger

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"math"
	"net/http"
	"os"
	"strconv"
	"time"

	"feishu-nextjs-blog/internal/httpx"
)

const maxWebhookBytes = 256 << 10

func equal(a, b string) bool {
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}

func signatureError(headers http.Header, key string, body []byte) string {
	timestamp := headers.Get("X-Lark-Request-Timestamp")
	nonce := headers.Get("X-Lark-Request-Nonce")
	signature := headers.Get("X-Lark-Signature")
	if timestamp == "" || nonce == "" || signature == "" {
		return "Missing Feishu webhook signature"
	}
	sum := sha256.Sum256(append([]byte(timestamp+nonce+key), body...))
	if !equal(signature, hex.EncodeToString(sum[:])) {
		return "Invalid Feishu webhook signature"
	}
	seconds, err := strconv.ParseFloat(timestamp, 64)
	if err != nil || math.IsNaN(seconds) || math.Abs(float64(time.Now().UnixMilli())-seconds*1000) > 600000 {
		return "Stale Feishu webhook signature"
	}
	return ""
}

func decrypt(encrypted, key string) []byte {
	const size = aes.BlockSize
	b, err := base64.StdEncoding.DecodeString(encrypted)
	if err != nil || len(b) <= size || len(b)%size != 0 {
		return nil
	}
	digest := sha256.Sum256([]byte(key))
	block, err := aes.NewCipher(digest[:])
	if err != nil {
		return nil
	}
	data := b[size:]
	cipher.NewCBCDecrypter(block, b[:size]).CryptBlocks(data, data)
	pad := int(data[len(data)-1])
	if pad == 0 || pad > size || !bytes.HasSuffix(data, bytes.Repeat([]byte{byte(pad)}, pad)) {
		return nil
	}
	return data[:len(data)-pad]
}

func parsePayload(raw []byte) map[string]any {
	var obj map[string]any
	if json.Unmarshal(raw, &obj) != nil {
		return nil
	}
	for _, key := range []string{"event", "header"} {
		if _, ok := obj[key].(map[string]any); obj[key] != nil && !ok {
			return nil
		}
	}
	return obj
}

func Webhook(w http.ResponseWriter, r *http.Request) {
	reject := func(status int, message string) { httpx.JSON(w, status, map[string]any{"code": 1, "message": message}) }
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		reject(405, "Method not allowed")
		return
	}
	appID, token, key := httpx.Env("FEISHU_APP_ID"), httpx.Env("FEISHU_VERIFICATION_TOKEN"), httpx.Env("FEISHU_ENCRYPT_KEY")
	if appID == "" || token == "" || (os.Getenv("VERCEL") != "" && key == "") {
		reject(503, "Feishu webhook is not configured")
		return
	}
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxWebhookBytes))
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		reject(413, "Feishu webhook payload is too large")
		return
	}
	if err != nil {
		reject(400, "Invalid Feishu webhook body")
		return
	}
	payload := parsePayload(raw)
	if payload == nil {
		reject(400, "Invalid Feishu webhook JSON")
		return
	}
	const verification = "url_verification"
	if key != "" && payload["type"] != verification {
		encrypted, _ := payload["encrypt"].(string)
		signed := r.Header.Get("X-Lark-Signature") != ""
		if signed || encrypted == "" {
			if msg := signatureError(r.Header, key, raw); msg != "" {
				reject(401, msg)
				return
			}
		}
		if encrypted == "" {
			reject(400, "Missing encrypted Feishu payload")
			return
		}
		plain := decrypt(encrypted, key)
		if plain == nil {
			reject(400, "Invalid encrypted Feishu payload")
			return
		}
		payload = parsePayload(plain)
		if payload == nil {
			reject(400, "Invalid decrypted Feishu webhook JSON")
			return
		}
		// Feishu can send an encrypted verification challenge without a signature.
		if !signed && payload["type"] != verification {
			reject(401, "Missing Feishu webhook signature")
			return
		}
	}
	header, _ := payload["header"].(map[string]any)
	source := header
	if payload["type"] == verification {
		source = payload
	}
	received, _ := source["token"].(string)
	if !equal(token, received) {
		reject(401, "Invalid Feishu verification token")
		return
	}
	if payload["type"] == verification {
		challenge, _ := payload["challenge"].(string)
		if challenge == "" {
			reject(400, "Missing Feishu challenge")
			return
		}
		httpx.JSON(w, 200, map[string]string{"challenge": challenge})
		return
	}
	id, _ := header["app_id"].(string)
	if !equal(appID, id) {
		reject(401, "Invalid Feishu app id")
		return
	}
	event, _ := payload["event"].(map[string]any)
	if header["event_type"] == "drive.file.edit_v1" && event["file_type"] == "docx" {
		eventID, _ := header["event_id"].(string)
		fileToken, _ := event["file_token"].(string)
		if eventID == "" || fileToken == "" {
			reject(400, "Invalid Feishu file edit event")
			return
		}
		if err := recordChange(r.Context(), queueClient(r, ""), eventID); err != nil {
			reject(503, "Unable to persist Feishu event")
			return
		}
	}
	httpx.JSON(w, 200, map[string]int{"code": 0})
}
