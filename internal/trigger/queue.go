package trigger

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"feishu-nextjs-blog/internal/httpx"
)

const topic = "feishu-sync"

var (
	regionName   = regexp.MustCompile(`^[a-z]{2,5}[0-9]{1,2}$`)
	consumerName = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)
	transport    = &http.Client{Timeout: 10 * time.Second}
)

type queue struct {
	base, token, deployment string
}

func queueClient(r *http.Request, region string) queue {
	deployment := httpx.Env("VERCEL_DEPLOYMENT_ID")
	if deployment == "" {
		// A Vercel CLI broker has a separate token. Never send a project OIDC token to it.
		broker, err := url.Parse(httpx.Env("VERCEL_QUEUE_BASE_URL"))
		if err == nil && (broker.Hostname() == "localhost" || broker.Hostname() == "127.0.0.1" || broker.Hostname() == "::1") {
			return queue{base: strings.TrimRight(broker.String(), "/"), token: httpx.Env("VERCEL_QUEUE_TOKEN")}
		}
		return queue{}
	}
	if region == "" {
		region = httpx.Env("VERCEL_REGION")
	}
	if region == "" {
		region = "iad1"
	}
	if !regionName.MatchString(region) {
		return queue{}
	}
	token := r.Header.Get("X-Vercel-OIDC-Token")
	if token == "" {
		token = httpx.Env("VERCEL_OIDC_TOKEN")
	}
	return queue{base: "https://" + region + ".vercel-queue.com", token: token, deployment: deployment}
}

// Vercel Queues HTTP API v3. A receive-by-ID response is one NDJSON record.
func (q queue) request(ctx context.Context, method, path string, body any, headers http.Header) ([]byte, int, error) {
	if q.token == "" {
		return nil, 0, errors.New("Vercel Queue is not configured")
	}
	var data []byte
	var err error
	if body != nil {
		data, err = json.Marshal(body)
		if err != nil {
			return nil, 0, err
		}
	}
	req, err := http.NewRequestWithContext(ctx, method, q.base+"/api/v3/topic/"+topic+path, bytes.NewReader(data))
	if err != nil {
		return nil, 0, err
	}
	if headers != nil {
		req.Header = headers
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Authorization", "Bearer "+q.token)
	if q.deployment != "" {
		req.Header.Set("Vqs-Deployment-Id", q.deployment)
	}
	resp, err := transport.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err == nil && resp.StatusCode/100 != 2 {
		err = fmt.Errorf("queue request failed (%d)", resp.StatusCode)
	}
	return b, resp.StatusCode, err
}

func (q queue) send(ctx context.Context, msg wakeup, delay int64, key string) error {
	_, _, err := q.request(ctx, http.MethodPost, "", msg, http.Header{
		"Vqs-Delay-Seconds":     {strconv.FormatInt(delay, 10)},
		"Vqs-Idempotency-Key":   {key},
		"Vqs-Retention-Seconds": {strconv.Itoa(retentionSeconds)},
	})
	return err
}

type delivery struct {
	MessageID string `json:"messageId"`
	Receipt   string `json:"receiptHandle"`
	Count     int    `json:"deliveryCount"`
	Body      []byte `json:"body"`
}

func (q queue) visibility(ctx context.Context, path string, seconds int) error {
	_, _, err := q.request(ctx, http.MethodPatch, path, map[string]int{"visibilityTimeoutSeconds": seconds}, nil)
	return err
}

func (q queue) consume(ctx context.Context, consumer string, d delivery) error {
	path := consumer + "/lease/" + url.PathEscape(d.Receipt)
	var msg wakeup
	var err error
	if json.Unmarshal(d.Body, &msg) == nil && msg.EventID != "" && msg.Generation > 0 && msg.Generation <= maxSafeInteger {
		err = processWakeup(ctx, q, msg)
	} else {
		log.Print("Ignoring invalid Feishu sync queue payload")
	}
	if err != nil {
		if d.Count < 10 {
			return q.visibility(ctx, path, min(3600, 60<<(d.Count-1)))
		}
		log.Printf("Feishu sync queue retries exhausted after %d deliveries (%T)", d.Count, err)
	}
	_, _, err = q.request(ctx, http.MethodDelete, path, nil, nil)
	return err
}

func Queue(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusOK)
		return
	}
	invalid := func(message string) { httpx.JSON(w, 400, map[string]string{"error": message}) }
	failed := func() { httpx.JSON(w, 500, map[string]string{"error": "Failed to process queue message"}) }
	ctx := r.Context()
	h := r.Header
	region := h.Get("Ce-Vqsregion")
	group, id, name := h.Get("Ce-Vqsconsumergroup"), h.Get("Ce-Vqsmessageid"), h.Get("Ce-Vqsqueuename")
	receipt := h.Get("Ce-Vqsreceipthandle")
	if h.Get("Ce-Type") != "com.vercel.queue.v2beta" {
		if !strings.Contains(h.Get("Content-Type"), "application/cloudevents+json") {
			invalid("Invalid content type: expected 'application/cloudevents+json'")
			return
		}
		var envelope struct {
			ID, Source, Type string
			Data             struct{ MessageID, ConsumerGroup, QueueName string }
		}
		if httpx.Decode(w, r, &envelope) != nil || envelope.ID == "" || envelope.Source == "" || envelope.Type != "com.vercel.queue.v1beta" {
			invalid("Invalid CloudEvent: missing required fields")
			return
		}
		group, id, name = envelope.Data.ConsumerGroup, envelope.Data.MessageID, envelope.Data.QueueName
		region, receipt = "", ""
	}
	if name != topic || !consumerName.MatchString(group) || id == "" || id == "." || id == ".." || (region != "" && !regionName.MatchString(region)) {
		invalid("Invalid CloudEvent: missing or invalid queue metadata")
		return
	}
	q := queueClient(r, region)
	consumer := "/consumer/" + group
	d := delivery{MessageID: id, Receipt: receipt, Count: 1}
	if receipt != "" {
		if raw := h.Get("Ce-Vqsdeliverycount"); raw != "" {
			count, err := strconv.Atoi(raw)
			if err != nil || count < 1 {
				invalid("Invalid CloudEvent delivery count")
				return
			}
			d.Count = count
		}
		var err error
		d.Body, err = io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
		if err != nil || len(d.Body) == 0 {
			invalid("Binary mode callback with receipt handle is missing payload")
			return
		}
		// Confirm an active lease before trusting an inline callback, then cover the 60 s function budget.
		if receipt == "." || receipt == ".." || q.visibility(ctx, consumer+"/lease/"+url.PathEscape(receipt), leaseSeconds) != nil {
			failed()
			return
		}
	} else {
		body, status, err := q.request(ctx, http.MethodPost, consumer+"/id/"+url.PathEscape(id), nil, http.Header{
			"Accept":                         {"application/x-ndjson"},
			"Vqs-Visibility-Timeout-Seconds": {strconv.Itoa(leaseSeconds)},
		})
		if err != nil {
			var duplicate struct{ OriginalMessageID string }
			if status == 410 || (status == 409 && json.Unmarshal(body, &duplicate) == nil && duplicate.OriginalMessageID != "") {
				reason := "already_processed"
				if status == 409 {
					reason = "not_available"
				}
				httpx.JSON(w, 200, map[string]string{"status": "skipped", "reason": reason, "messageId": id})
				return
			}
			failed()
			return
		}
		if json.Unmarshal(body, &d) != nil || d.MessageID != id || d.Receipt == "" || d.Count < 1 {
			failed()
			return
		}
	}
	if q.consume(ctx, consumer, d) != nil {
		failed()
		return
	}
	httpx.JSON(w, 200, map[string]string{"status": "success"})
}
