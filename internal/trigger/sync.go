package trigger

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"feishu-nextjs-blog/internal/feishu"
	"feishu-nextjs-blog/internal/firebase"
	"feishu-nextjs-blog/internal/httpx"
	"feishu-nextjs-blog/internal/publish"
)

type outcome struct {
	Status     string `json:"status"`
	Generation int64  `json:"generation"`
}

func runSync(ctx context.Context, generation int64) (outcome, map[string]any, error) {
	claim := lease{rand.Text(), generation, time.Now().UnixMilli() + leaseSeconds*1000}
	result := outcome{"locked", generation}
	acquired, err := updateState(ctx, func(s *state) bool {
		result.Generation = s.Generation
		if s.Generation != generation || (s.Lease != nil && s.Lease.ExpiresAt > time.Now().UnixMilli()) {
			return false
		}
		s.Lease = &claim
		return true
	})
	if err != nil || !acquired {
		return result, nil, err
	}

	data, syncErr := publish.Sync(ctx, false)
	finish := func(success bool) error {
		_, err := updateState(ctx, func(s *state) bool {
			if s.Lease == nil || s.Lease.ID != claim.ID || s.Lease.Generation != generation {
				return false
			}
			s.Lease = nil
			if success {
				s.Processed = max(s.Processed, generation)
				if s.Generation <= generation {
					s.LastEventAt, s.BurstStartedAt = nil, nil
				}
			}
			return true
		})
		return err
	}
	if syncErr == nil {
		if syncErr = finish(true); syncErr == nil {
			return outcome{"synced", generation}, data, nil
		}
	}
	if err := finish(false); err != nil {
		return result, nil, err
	}
	return result, nil, syncErr
}

func readState(ctx context.Context) (state, error) {
	var raw json.RawMessage
	if err := firebase.Read(ctx, statePath, &raw); err != nil {
		return state{}, err
	}
	return normalize(raw), nil
}

func processWakeup(ctx context.Context, q queue, msg wakeup) error {
	s, err := readState(ctx)
	if err != nil || s.Processed >= s.Generation {
		return err
	}
	now := time.Now().UnixMilli()
	last, start := now, now
	if s.LastEventAt != nil {
		last = *s.LastEventAt
	}
	if s.BurstStartedAt != nil {
		start = *s.BurstStartedAt
	}
	dueAt := min(last+debounceSeconds*1000, start+600000)
	if dueAt > now {
		msg.Generation = s.Generation
		return q.send(ctx, msg, (dueAt-now+999)/1000, fmt.Sprintf("feishu:g%d:%d", s.Generation, dueAt))
	}
	_, _, err = runSync(ctx, s.Generation)
	return err
}

func scheduledSync(ctx context.Context) (outcome, map[string]any, error) {
	if !firebase.Configured() {
		data, err := publish.Sync(ctx, false)
		return outcome{"synced", 0}, data, err
	}
	s, err := readState(ctx)
	if err != nil {
		return outcome{}, nil, err
	}
	return runSync(ctx, s.Generation)
}

func Cron(w http.ResponseWriter, r *http.Request) {
	secret := httpx.Env("CRON_SECRET")
	if secret == "" || !equal("Bearer "+secret, r.Header.Get("Authorization")) {
		httpx.JSON(w, 401, map[string]any{"status": false, "message": "Unauthorized"})
		return
	}
	subscriptions, err := feishu.ReconcileSubscriptions(r.Context())
	if err != nil {
		subscriptions = map[string]any{"failed": true, "message": "Subscription reconciliation failed"}
	}
	result, data, err := scheduledSync(r.Context())
	if err != nil {
		httpx.JSON(w, 500, map[string]any{"status": false, "error": "Feishu sync failed"})
		return
	}
	if result.Status == "locked" {
		w.Header().Set("Retry-After", strconv.Itoa(leaseSeconds))
		httpx.JSON(w, 503, map[string]any{"status": false, "error": "Another Feishu sync is already running", "trigger": result, "subscriptions": subscriptions})
		return
	}
	httpx.JSON(w, 200, map[string]any{"status": true, "data": data, "trigger": result, "subscriptions": subscriptions})
}
