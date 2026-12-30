package services

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"

	"feishu-nextjs-blog/internal/httpx"
)

var deviceInfo = map[string]struct{ model, id string }{
	"Computer":   {"MacBook Pro M1", "device-mac"},
	"Smartphone": {"iPhone 13 Pro", "device-iphone"},
	"Tablet":     {"iPad Mini 6", "device-ipad"},
	"Smartwatch": {"Apple Watch Series 7", "device-watch"},
	"Speaker":    {"Sony", "device-speaker"},
	"TV":         {"Android TV", "device-tv"},
}

func player(ctx context.Context, endpoint string) (object, error) {
	id := httpx.Env("SPOTIFY_CLIENT_ID")
	secret := httpx.Env("SPOTIFY_CLIENT_SECRET")
	refresh := httpx.Env("SPOTIFY_REFRESH_TOKEN")
	if id == "" || secret == "" || refresh == "" {
		return nil, nil
	}

	form := url.Values{"grant_type": {"refresh_token"}, "refresh_token": {refresh}}
	response, err := fetchObject(ctx, "https://accounts.spotify.com/api/token", http.Header{
		"Content-Type":  {"application/x-www-form-urlencoded"},
		"Authorization": {"Basic " + base64.StdEncoding.EncodeToString([]byte(id+":"+secret))},
	}, strings.NewReader(form.Encode()))
	token, ok := response["access_token"].(string)
	if err != nil || !ok {
		return nil, errors.New("invalid Spotify token")
	}

	status, _, body, err := fetch(ctx, "https://api.spotify.com/v1/me/player/"+endpoint, http.Header{"Authorization": {"Bearer " + token}}, nil)
	if status == 204 || status > 400 {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var data object
	if json.Unmarshal(body, &data) != nil || data == nil {
		return nil, errors.New("invalid Spotify response")
	}
	return data, nil
}

func AvailableDevices(w http.ResponseWriter, r *http.Request) {
	data, err := player(r.Context(), "devices")
	devices, ok := data["devices"].([]any)
	if err != nil || (data != nil && !ok) {
		http.Error(w, "Internal Server Error", 500)
		return
	}
	result := make([]object, 0, len(devices))
	for _, raw := range devices {
		device, _ := raw.(object)
		kind, ok := device["type"].(string)
		if !ok || !is[string](device["name"]) || !is[bool](device["is_active"]) {
			http.Error(w, "Internal Server Error", 500)
			return
		}
		info, found := deviceInfo[kind]
		if !found {
			info.model, info.id = "Unknown Device", "device-unknown"
		}
		result = append(result, object{"name": device["name"], "type": kind, "is_active": device["is_active"], "model": info.model, "id": info.id})
	}
	cached(w, result)
}

func NowPlaying(w http.ResponseWriter, r *http.Request) {
	data, err := player(r.Context(), "currently-playing")
	if value, ok := data["is_playing"]; err != nil || (ok && !is[bool](value)) {
		http.Error(w, "Internal Server Error", 500)
		return
	}
	if data["item"] == nil {
		cached(w, nil)
		return
	}
	track, _ := data["item"].(object)
	result := trackInfo(track)
	if result == nil {
		http.Error(w, "Internal Server Error", 500)
		return
	}
	cached(w, result)
}

func trackInfo(track object) object {
	album, _ := track["album"].(object)
	links, _ := track["external_urls"].(object)
	images, hasImages := album["images"].([]any)
	artists, hasArtists := track["artists"].([]any)
	if !hasImages || !hasArtists || !is[string](album["name"]) || !is[string](track["name"]) || !is[string](links["spotify"]) {
		return nil
	}
	names := make([]string, len(artists))
	for i, raw := range artists {
		artist, _ := raw.(object)
		name, ok := artist["name"].(string)
		if !ok {
			return nil
		}
		names[i] = name
	}
	result := object{"album": album["name"], "title": track["name"], "songUrl": links["spotify"], "artist": strings.Join(names, ", ")}
	for _, raw := range images {
		image, _ := raw.(object)
		width, ok := image["width"]
		if !ok || (width != nil && !is[float64](width)) || !is[string](image["url"]) {
			return nil
		}
		if width == float64(640) && result["albumImageUrl"] == nil {
			result["albumImageUrl"] = image["url"]
		}
	}
	return result
}
