package trigger

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"slices"
	"time"

	"feishu-nextjs-blog/internal/firebase"
)

const (
	statePath        = "system/feishu-sync-trigger"
	maxSafeInteger   = 1<<53 - 1
	leaseSeconds     = 120
	debounceSeconds  = 120
	retentionSeconds = 86400
)

type wakeup struct {
	EventID    string `json:"eventId"`
	Generation int64  `json:"generation"`
}

type recentEvent struct {
	Generation int64 `json:"generation"`
	ReceivedAt int64 `json:"receivedAt"`
}

type lease struct {
	ID         string `json:"id"`
	Generation int64  `json:"generation"`
	ExpiresAt  int64  `json:"expiresAt"`
}

type state struct {
	Version        int                    `json:"version"`
	Generation     int64                  `json:"generation"`
	Processed      int64                  `json:"processedGeneration"`
	BurstStartedAt *int64                 `json:"burstStartedAt"`
	LastEventAt    *int64                 `json:"lastEventAt"`
	Recent         map[string]recentEvent `json:"recentEvents"`
	Lease          *lease                 `json:"lease"`
}

func integer(value any) *int64 {
	n, ok := value.(float64)
	if !ok || n < 0 || n > maxSafeInteger || float64(int64(n)) != n {
		return nil
	}
	return new(int64(n))
}

// Firebase omits null fields. Preserve valid siblings when a legacy field is malformed.
func normalize(raw json.RawMessage) state {
	s := state{Version: 1, Recent: make(map[string]recentEvent)}
	var data map[string]any
	if json.Unmarshal(raw, &data) != nil {
		return s
	}
	gen := integer(data["generation"])
	if gen == nil {
		return s
	}
	s.Generation = *gen
	if processed := integer(data["processedGeneration"]); processed != nil {
		s.Processed = min(*processed, s.Generation)
	}
	s.BurstStartedAt = integer(data["burstStartedAt"])
	s.LastEventAt = integer(data["lastEventAt"])
	recent, _ := data["recentEvents"].(map[string]any)
	for id, item := range recent {
		record, _ := item.(map[string]any)
		generation, at := integer(record["generation"]), integer(record["receivedAt"])
		if id != "" && generation != nil && at != nil {
			s.Recent[id] = recentEvent{*generation, *at}
		}
	}
	lock, _ := data["lease"].(map[string]any)
	id, _ := lock["id"].(string)
	generation, expires := integer(lock["generation"]), integer(lock["expiresAt"])
	if id != "" && generation != nil && expires != nil {
		s.Lease = &lease{id, *generation, *expires}
	}
	return s
}

func updateState(ctx context.Context, change func(*state) bool) (bool, error) {
	return firebase.Transaction(ctx, statePath, func(raw json.RawMessage) (any, bool, error) {
		s := normalize(raw)
		commit := change(&s)
		if s.Generation > maxSafeInteger {
			return nil, false, errors.New("Feishu generation overflow")
		}
		return s, commit, nil
	})
}

func recordChange(ctx context.Context, q queue, eventID string) error {
	now := time.Now().UnixMilli()
	var generation int64
	_, err := updateState(ctx, func(s *state) bool {
		maps.DeleteFunc(s.Recent, func(_ string, e recentEvent) bool { return now-e.ReceivedAt > retentionSeconds*1000 })
		if existing, ok := s.Recent[eventID]; ok {
			generation = existing.Generation
			return true
		}
		if s.Processed >= s.Generation || s.BurstStartedAt == nil || (s.Lease != nil && s.Lease.Generation == s.Generation) {
			s.BurstStartedAt = &now
		}
		s.LastEventAt = &now
		s.Generation++
		generation = s.Generation
		if len(s.Recent) >= 256 {
			ids := slices.SortedFunc(maps.Keys(s.Recent), func(a, b string) int {
				left, right := s.Recent[a], s.Recent[b]
				if left.ReceivedAt != right.ReceivedAt {
					return int(right.ReceivedAt - left.ReceivedAt)
				}
				return int(right.Generation - left.Generation)
			})
			for _, id := range ids[255:] {
				delete(s.Recent, id)
			}
		}
		s.Recent[eventID] = recentEvent{generation, now}
		return true
	})
	if err != nil {
		return err
	}
	// Retry the send even for duplicates. The previous attempt may have stopped after commit.
	return q.send(ctx, wakeup{eventID, generation}, debounceSeconds, "feishu:"+eventID)
}
