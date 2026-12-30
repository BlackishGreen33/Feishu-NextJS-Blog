package services

import (
	"context"
	"net/http"

	"feishu-nextjs-blog/internal/httpx"
)

func wakaData(ctx context.Context, token, endpoint string) (object, bool) {
	if token == "" {
		return nil, false
	}
	response, err := fetchObject(ctx, "https://wakatime.com/api/v1/users/current/"+endpoint, http.Header{"Authorization": {"Bearer " + token}}, nil)
	data, ok := response["data"].(object)
	return data, err == nil && (ok || response["data"] == nil)
}

func weeklyStats(ctx context.Context, token string) object {
	empty := object{
		"configured": token != "", "last_update": nil, "start_date": nil, "end_date": nil,
		"categories": []any{}, "best_day": object{"date": nil, "text": nil},
		"human_readable_daily_average": nil, "human_readable_total": nil,
		"languages": []any{}, "editors": []any{},
	}
	data, ok := wakaData(ctx, token, "stats/last_7_days")
	if !ok {
		return empty
	}
	best := object{}
	result := object{"configured": true, "best_day": best}
	for from, to := range map[string]string{
		"start": "start_date", "end": "end_date", "modified_at": "last_update",
		"human_readable_daily_average_including_other_language": "human_readable_daily_average",
		"human_readable_total_including_other_language":         "human_readable_total",
	} {
		if value, ok := data[from]; ok {
			if value != nil && !is[string](value) {
				return empty
			}
			result[to] = value
		}
	}
	if data["best_day"] != nil {
		day, ok := data["best_day"].(object)
		if !ok {
			return empty
		}
		for _, key := range []string{"date", "text"} {
			if value, ok := day[key]; ok {
				if value != nil && !is[string](value) {
					return empty
				}
				best[key] = value
			}
		}
	}
	for _, key := range []string{"categories", "languages", "editors"} {
		if value, ok := data[key]; ok && (value != nil || key != "languages") {
			list, ok := value.([]any)
			if !ok && value != nil {
				return empty
			}
			for _, entry := range list {
				a, _ := entry.(object)
				if !is[string](a["name"]) || !is[float64](a["hours"]) || !is[float64](a["minutes"]) {
					return empty
				}
				if p, ok := a["percent"]; ok && !is[float64](p) {
					return empty
				}
			}
			if key == "languages" && len(list) > 3 {
				value = list[:3]
			}
			result[key] = value
		}
	}
	return result
}

func ReadStats(w http.ResponseWriter, r *http.Request) {
	token := httpx.Env("WAKATIME_ACCESS_TOKEN")
	result := weeklyStats(r.Context(), token)
	data, ok := wakaData(r.Context(), token, "all_time_since_today")
	all := object{"configured": token != ""}
	if !ok || (data["text"] != nil && !is[string](data["text"])) || (data["total_seconds"] != nil && !is[float64](data["total_seconds"])) {
		all["text"], all["total_seconds"] = nil, 0
	} else {
		for _, key := range []string{"text", "total_seconds"} {
			if value, ok := data[key]; ok {
				all[key] = value
			}
		}
	}
	result["all_time_since_today"] = all
	cached(w, result)
}
