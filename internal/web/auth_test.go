package web

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	testBotToken = "1:test-token"
	memberID     = 7
	strangerID   = 8
)

type fakeMembers struct {
	member map[int64]bool
	err    error
}

func newFakeMembers() *fakeMembers {
	return &fakeMembers{member: map[int64]bool{memberID: true}}
}

func (f *fakeMembers) IsMember(_ context.Context, userID int64) (bool, error) {
	return f.member[userID], f.err
}

func hmacSHA256(key, msg []byte) []byte {
	h := hmac.New(sha256.New, key)
	h.Write(msg)
	return h.Sum(nil)
}

func signInitData(token string, userID int64, authDate time.Time) string {
	values := url.Values{
		"auth_date": {strconv.FormatInt(authDate.Unix(), 10)},
		"user":      {fmt.Sprintf(`{"id":%d,"first_name":"Test"}`, userID)},
	}
	check := "auth_date=" + values.Get("auth_date") + "\nuser=" + values.Get("user")
	secret := hmacSHA256([]byte("WebAppData"), []byte(token))
	values.Set("hash", hex.EncodeToString(hmacSHA256(secret, []byte(check))))
	return values.Encode()
}

func signIn(h http.Handler, userID int64, cookies ...*http.Cookie) *http.Response {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/session", strings.NewReader(signInitData(testBotToken, userID, time.Now())))
	for _, c := range cookies {
		req.AddCookie(c)
	}
	h.ServeHTTP(rec, req)
	return rec.Result()
}

func sessionFor(t *testing.T, h http.Handler, userID int64) *http.Cookie {
	t.Helper()
	cookies := signIn(h, userID).Cookies()
	require.Len(t, cookies, 1)
	return cookies[0]
}

func testOptions() Options {
	return Options{
		Static:   fstest.MapFS{},
		Watcher:  &fakeWatcher{values: [][]byte{[]byte("[]")}},
		Feeds:    []Feed{{Name: "movies", Title: "Movies"}},
		BotToken: testBotToken,
		Members:  newFakeMembers(),
	}
}

func TestCreateSession(t *testing.T) {
	tests := []struct {
		name       string
		initData   string
		memberErr  error
		wantStatus int
	}{
		{"group member", signInitData(testBotToken, memberID, time.Now()), nil, http.StatusOK},
		{"not a group member", signInitData(testBotToken, strangerID, time.Now()), nil, http.StatusForbidden},
		{"signed with another token", signInitData("2:other-token", memberID, time.Now()), nil, http.StatusUnauthorized},
		{"older than a day", signInitData(testBotToken, memberID, time.Now().Add(-25*time.Hour)), nil, http.StatusUnauthorized},
		{"membership check fails", signInitData(testBotToken, memberID, time.Now()), errors.New("telegram down"), http.StatusServiceUnavailable},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			members := newFakeMembers()
			members.err = tt.memberErr
			opts := testOptions()
			opts.Members = members
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/api/session", strings.NewReader(tt.initData))

			newRouter(opts, slog.New(slog.DiscardHandler)).ServeHTTP(rec, req)

			assert.Equal(t, tt.wantStatus, rec.Code)
			cookies := rec.Result().Cookies()
			if tt.wantStatus != http.StatusOK {
				assert.Empty(t, cookies)
				return
			}
			assert.JSONEq(t, `[{"name":"movies","title":"Movies"}]`, rec.Body.String())
			require.Len(t, cookies, 1)
			c := cookies[0]
			assert.Equal(t, sessionCookie, c.Name)
			assert.Equal(t, "/api/", c.Path)
			assert.True(t, c.HttpOnly)
			assert.True(t, c.Secure)
			assert.True(t, c.Partitioned)
			assert.Equal(t, http.SameSiteNoneMode, c.SameSite)
			assert.Positive(t, c.MaxAge)
			assert.NotEmpty(t, c.Value)
			assert.NotContains(t, c.Value, "auth_date")
		})
	}
}

func TestCreateSessionRenewsToken(t *testing.T) {
	h := newRouter(testOptions(), slog.New(slog.DiscardHandler))
	first := sessionFor(t, h, memberID)

	again := signIn(h, memberID, first).Cookies()

	require.Len(t, again, 1)
	assert.NotEqual(t, first.Value, again[0].Value)
}

func TestStreamRequiresSession(t *testing.T) {
	tests := []struct {
		name       string
		signIn     bool
		cookie     *http.Cookie
		afterLogin func(*fakeMembers)
		wantStatus int
	}{
		{name: "no cookie", wantStatus: http.StatusUnauthorized},
		{name: "made-up token", cookie: &http.Cookie{Name: sessionCookie, Value: "made-up"}, wantStatus: http.StatusUnauthorized},
		{name: "member session", signIn: true, wantStatus: http.StatusOK},
		{name: "left the group after signing in", signIn: true, afterLogin: func(f *fakeMembers) { f.member[memberID] = false }, wantStatus: http.StatusForbidden},
		{name: "membership check fails", signIn: true, afterLogin: func(f *fakeMembers) { f.err = errors.New("telegram down") }, wantStatus: http.StatusServiceUnavailable},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			members := newFakeMembers()
			opts := testOptions()
			opts.Members = members
			h := newRouter(opts, slog.New(slog.DiscardHandler))
			cookie := tt.cookie
			if tt.signIn {
				cookie = sessionFor(t, h, memberID)
			}
			if tt.afterLogin != nil {
				tt.afterLogin(members)
			}
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/api/queue/movies/stream", nil)
			if cookie != nil {
				req.AddCookie(cookie)
			}

			h.ServeHTTP(rec, req)

			assert.Equal(t, tt.wantStatus, rec.Code)
		})
	}
}
