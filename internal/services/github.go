package services

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"maps"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"feishu-nextjs-blog/internal/httpx"
)

//go:embed github.json
var accountsJSON []byte

var accounts []struct {
	Username string
	Type     string
	Active   bool `json:"is_active"`
}

func init() {
	if err := json.Unmarshal(accountsJSON, &accounts); err != nil {
		panic(err)
	}
}

const githubQuery = `query($username: String!) {
 user(login: $username) {
  contributionsCollection {
   contributionCalendar {
    colors totalContributions
    months { firstDay name totalWeeks }
    weeks { contributionDays { color contributionCount date } firstDay }
   }
  }
 }
}`

func GitHub(w http.ResponseWriter, r *http.Request) {
	kind := r.URL.Query().Get("type")
	result := object{"configured": false, "contributionsCollection": nil}
	for _, account := range accounts {
		if !account.Active || account.Type != kind {
			continue
		}
		if kind == "personal" {
			if token := httpx.Env("GITHUB_READ_USER_TOKEN_PERSONAL"); token != "" {
				result["configured"] = true
				if user := githubUser(r.Context(), account.Username, token); user != nil {
					cached(w, user)
					return
				}
			}
		}
		_, _, html, err := fetch(r.Context(), "https://github.com/users/"+url.PathEscape(account.Username)+"/contributions", nil, nil)
		if err == nil {
			result["configured"] = false
			result["contributionsCollection"] = object{"contributionCalendar": publicCalendar(string(html))}
		}
		break
	}
	cached(w, result)
}

func githubUser(ctx context.Context, username, token string) object {
	body, _ := json.Marshal(object{"query": githubQuery, "variables": object{"username": username}})
	response, err := fetchObject(ctx, "https://api.github.com/graphql", http.Header{
		"Content-Type": {"application/json"}, "Authorization": {"bearer " + token},
	}, bytes.NewReader(body))
	data, ok := response["data"].(object)
	if err != nil || (!ok && response["data"] != nil) {
		return nil
	}
	user, ok := data["user"].(object)
	if !ok {
		if data["user"] != nil {
			return nil
		}
		return object{"configured": true}
	}
	if user["contributionsCollection"] != nil {
		collection, _ := user["contributionsCollection"].(object)
		calendar, _ := collection["contributionCalendar"].(object)
		if !validCalendar(calendar) {
			return nil
		}
	}
	user["configured"] = true
	return user
}

func validCalendar(calendar object) bool {
	colors, hasColors := calendar["colors"].([]any)
	months, hasMonths := calendar["months"].([]any)
	weeks, hasWeeks := calendar["weeks"].([]any)
	if !hasColors || !hasMonths || !hasWeeks || !is[float64](calendar["totalContributions"]) {
		return false
	}
	for _, color := range colors {
		if !is[string](color) {
			return false
		}
	}
	for _, value := range months {
		month, _ := value.(object)
		if !is[string](month["name"]) || !is[string](month["firstDay"]) || !is[float64](month["totalWeeks"]) {
			return false
		}
	}
	for _, value := range weeks {
		week, _ := value.(object)
		days, ok := week["contributionDays"].([]any)
		if !ok || !is[string](week["firstDay"]) {
			return false
		}
		for _, value := range days {
			day, _ := value.(object)
			if !is[string](day["color"]) || !is[string](day["date"]) || !is[float64](day["contributionCount"]) {
				return false
			}
		}
	}
	return true
}

var (
	contributionTotal = regexp.MustCompile(`(?i)<h2[^>]*id="js-contribution-activity-description"[^>]*>\s*([\d,]+)\s*contributions`)
	monthLabel        = regexp.MustCompile(`(?s)<td class="ContributionCalendar-label" colspan="(\d+)"[^>]*>.*?<span aria-hidden="true"[^>]*>([^<]+)</span>`)
	dayCell           = regexp.MustCompile(`<td[^>]*data-date="([^"]+)"[^>]*id="contribution-day-component-(\d+)-(\d+)"[^>]*data-level="(\d+)"[^>]*class="ContributionCalendar-day"></td>\s*<tool-tip[^>]*>([^<]*)</tool-tip>`)
	contributionCount = regexp.MustCompile(`([\d,]+)\s+contribution`)
)

func count(match []string) int {
	if len(match) < 2 {
		return 0
	}
	n, _ := strconv.Atoi(strings.ReplaceAll(match[1], ",", ""))
	return n
}

func publicCalendar(html string) object {
	colors := []string{"#0e4429", "#006d32", "#26a641", "#39d353"}
	type week struct {
		FirstDay string         `json:"firstDay"`
		Rows     map[int]object `json:"-"`
		Days     []object       `json:"contributionDays"`
	}
	byColumn := map[int]*week{}

	for _, cell := range dayCell.FindAllStringSubmatch(html, -1) {
		row, _ := strconv.Atoi(cell[2])
		column, _ := strconv.Atoi(cell[3])
		level, _ := strconv.Atoi(cell[4])
		if byColumn[column] == nil {
			byColumn[column] = &week{FirstDay: cell[1], Rows: map[int]object{}}
		}
		n := count(contributionCount.FindStringSubmatch(cell[5]))
		color := ""
		if n > 0 {
			color = colors[min(max(level-1, 0), len(colors)-1)]
		}
		w := byColumn[column]
		w.Rows[row] = object{"color": color, "date": cell[1], "contributionCount": n}
	}
	columns := slices.Sorted(maps.Keys(byColumn))
	weeks := make([]*week, 0, len(columns))
	for _, column := range columns {
		w := byColumn[column]
		for _, row := range slices.Sorted(maps.Keys(w.Rows)) {
			w.Days = append(w.Days, w.Rows[row])
		}
		weeks = append(weeks, w)
	}
	months := []object{}
	cursor := 0
	for _, m := range monthLabel.FindAllStringSubmatch(html, -1) {
		firstDay := ""
		if cursor < len(weeks) {
			firstDay = weeks[cursor].FirstDay
		}
		span, _ := strconv.Atoi(m[1])
		months = append(months, object{"name": m[2], "totalWeeks": span, "firstDay": firstDay})
		cursor += min(span, len(weeks))
	}
	return object{"colors": colors, "totalContributions": count(contributionTotal.FindStringSubmatch(html)), "months": months, "weeks": weeks}
}
