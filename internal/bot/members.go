package bot

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	tgbot "github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

const (
	membershipTTL     = 5 * time.Minute
	membershipRetry   = time.Minute
	membershipTimeout = 5 * time.Second
)

type Members struct {
	tg     *tgbot.Bot
	chatID int64
	logger *slog.Logger

	mu    sync.Mutex
	cache map[int64]membership
}

type membership struct {
	member bool
	until  time.Time
}

func (b *Bot) Members(chatID int64) *Members {
	return &Members{tg: b.tg, chatID: chatID, logger: b.logger, cache: make(map[int64]membership)}
}

func (m *Members) IsMember(ctx context.Context, userID int64) (bool, error) {
	m.mu.Lock()
	cached, ok := m.cache[userID]
	m.mu.Unlock()
	if ok && time.Now().Before(cached.until) {
		return cached.member, nil
	}

	ctx, cancel := context.WithTimeout(ctx, membershipTimeout)
	defer cancel()
	cm, err := m.tg.GetChatMember(ctx, &tgbot.GetChatMemberParams{ChatID: m.chatID, UserID: userID})
	if err != nil {
		if !ok {
			return false, fmt.Errorf("get chat member: %w", err)
		}
		m.logger.Warn("membership check failed, using the last answer", "user_id", userID, "err", err)
		m.remember(userID, cached.member, membershipRetry)
		return cached.member, nil
	}
	member := inChat(cm)
	m.remember(userID, member, membershipTTL)
	return member, nil
}

func (m *Members) remember(userID int64, member bool, ttl time.Duration) {
	m.mu.Lock()
	m.cache[userID] = membership{member: member, until: time.Now().Add(ttl)}
	m.mu.Unlock()
}

func inChat(cm *models.ChatMember) bool {
	switch cm.Type {
	case models.ChatMemberTypeOwner, models.ChatMemberTypeAdministrator, models.ChatMemberTypeMember:
		return true
	case models.ChatMemberTypeRestricted:
		return cm.Restricted.IsMember
	default:
		return false
	}
}
