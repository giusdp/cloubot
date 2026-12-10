package web

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/alexedwards/scs/v2"
	tgbot "github.com/go-telegram/bot"
)

const (
	sessionCookie   = "cloubot_session"
	sessionLifetime = 24 * time.Hour
	userIDKey       = "userID"
)

type MemberChecker interface {
	IsMember(ctx context.Context, userID int64) (bool, error)
}

type authenticator struct {
	token    string
	members  MemberChecker
	sessions *scs.SessionManager
	logger   *slog.Logger
}

func newAuthenticator(token string, members MemberChecker, logger *slog.Logger) *authenticator {
	sessions := scs.New()
	sessions.Lifetime = sessionLifetime
	sessions.Cookie.Name = sessionCookie
	sessions.Cookie.Path = "/api/"
	sessions.Cookie.Secure = true
	// Telegram Web embeds the mini app in an iframe, where only these cookies get through.
	sessions.Cookie.SameSite = http.SameSiteNoneMode
	sessions.Cookie.Partitioned = true
	sessions.ErrorFunc = func(w http.ResponseWriter, _ *http.Request, err error) {
		logger.Error("session store failed", "err", err)
		http.Error(w, "try again later", http.StatusServiceUnavailable)
	}
	return &authenticator{token: token, members: members, sessions: sessions, logger: logger}
}

func (a *authenticator) authorize(w http.ResponseWriter, r *http.Request, userID int64) bool {
	if userID == 0 {
		http.Error(w, "sign in from Telegram", http.StatusUnauthorized)
		return false
	}
	member, err := a.members.IsMember(r.Context(), userID)
	switch {
	case err != nil:
		a.logger.Error("membership check failed", "err", err)
		http.Error(w, "try again later", http.StatusServiceUnavailable)
	case !member:
		a.logger.Warn("not a group member", "user_id", userID)
		http.Error(w, "group members only", http.StatusForbidden)
	default:
		return true
	}
	return false
}

func (a *authenticator) signIn(next http.Handler) http.Handler {
	return a.sessions.LoadAndSave(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		initData, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 8<<10))
		if err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}

		var userID int64
		data, err := tgbot.ValidateWebAppInitData(string(initData), a.token)
		switch {
		case err != nil:
			a.logger.Warn("sign in rejected", "err", err)
		case data.User != nil && data.CheckAuthDate(sessionLifetime) == nil:
			userID = data.User.ID
		}
		if !a.authorize(w, r, userID) {
			return
		}

		if err := a.sessions.RenewToken(r.Context()); err != nil {
			a.sessions.ErrorFunc(w, r, err)
			return
		}
		a.sessions.Put(r.Context(), userIDKey, userID)
		next.ServeHTTP(w, r)
	}))
}

func (a *authenticator) require(next http.Handler) http.Handler {
	return a.sessions.LoadAndSave(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if a.authorize(w, r, a.sessions.GetInt64(r.Context(), userIDKey)) {
			next.ServeHTTP(w, r)
		}
	}))
}
