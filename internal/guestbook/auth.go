package guestbook

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"feishu-nextjs-blog/internal/firebase"
	"feishu-nextjs-blog/internal/httpx"
	"github.com/golang-jwt/jwt/v5"
)

const certURL = "https://www.googleapis.com/robot/v1/metadata/x509/securetoken@system.gserviceaccount.com"

var signingKeys struct {
	sync.Mutex
	certs   map[string]string
	expires time.Time
}

func verificationKey(ctx context.Context, token *jwt.Token) (any, error) {
	id, _ := token.Header["kid"].(string)
	if id == "" {
		return nil, errors.New("Missing token key ID")
	}
	signingKeys.Lock()
	defer signingKeys.Unlock()
	if time.Now().After(signingKeys.expires) {
		ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, certURL, nil)
		if err != nil {
			return nil, err
		}
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			return nil, err
		}
		defer res.Body.Close()
		if res.StatusCode != http.StatusOK {
			return nil, errors.New("Unable to fetch Firebase signing keys")
		}
		var certs map[string]string
		if err := json.NewDecoder(res.Body).Decode(&certs); err != nil {
			return nil, err
		}
		signingKeys.certs = certs
		for part := range strings.SplitSeq(res.Header.Get("Cache-Control"), ",") {
			if age, ok := strings.CutPrefix(strings.TrimSpace(part), "max-age="); ok {
				seconds, _ := strconv.Atoi(age)
				signingKeys.expires = time.Now().Add(time.Duration(seconds) * time.Second)
			}
		}
	}
	return jwt.ParseRSAPublicKeyFromPEM([]byte(signingKeys.certs[id]))
}

type claims struct {
	jwt.RegisteredClaims
	AuthTime *jwt.NumericDate `json:"auth_time"`
	Name     string           `json:"name"`
	Email    string           `json:"email"`
	Picture  string           `json:"picture"`
}

type viewer struct {
	CanModerate     bool `json:"canModerate"`
	IsAuthenticated bool `json:"isAuthenticated"`
}

func ownsMessage(authorUID, viewerUID string) bool {
	return authorUID != "" && authorUID == viewerUID
}

func (v viewer) canDelete(isOwnMessage bool) bool {
	return v.IsAuthenticated && (v.CanModerate || isOwnMessage)
}

func authenticate(r *http.Request) (viewer, claims) {
	raw, bearer := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !bearer || strings.TrimSpace(raw) == "" {
		return viewer{}, claims{}
	}
	project := httpx.Env("FIREBASE_ADMIN_PROJECT_ID")
	var c claims
	_, err := jwt.ParseWithClaims(strings.TrimSpace(raw), &c, func(t *jwt.Token) (any, error) {
		return verificationKey(r.Context(), t)
	}, jwt.WithValidMethods([]string{"RS256"}), jwt.WithAudience(project),
		jwt.WithIssuer("https://securetoken.google.com/"+project), jwt.WithExpirationRequired(), jwt.WithIssuedAt())
	if err != nil || len(c.Audience) != 1 || c.IssuedAt == nil || c.AuthTime == nil || c.AuthTime.After(time.Now()) || len(c.Subject) > 128 || !firebase.ValidKey(c.Subject) {
		return viewer{}, claims{}
	}
	for uid := range strings.SplitSeq(httpx.Env("GUESTBOOK_ADMIN_UIDS"), ",") {
		if strings.TrimSpace(uid) == c.Subject {
			return viewer{CanModerate: true, IsAuthenticated: true}, c
		}
	}
	return viewer{IsAuthenticated: true}, c
}
