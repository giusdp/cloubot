package bot

import (
	"context"
	"log/slog"

	tgbot "github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

func EchoHandler(logger *slog.Logger) tgbot.HandlerFunc {
	return func(ctx context.Context, b *tgbot.Bot, update *models.Update) {
		if update.Message == nil || update.Message.Text == "" {
			return
		}
		chatID := update.Message.Chat.ID
		params := &tgbot.SendMessageParams{
			ChatID: chatID,
			Text:   update.Message.Text,
		}
		if _, err := b.SendMessage(ctx, params); err != nil {
			logger.Error("send message failed", "chat_id", chatID, "err", err)
		}
	}
}
