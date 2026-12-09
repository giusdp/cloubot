package main

import (
	"context"
	"log/slog"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

func EchoHandler(logger *slog.Logger) func(ctx context.Context, b *bot.Bot, update *models.Update) {
	closure := func(ctx context.Context, b *bot.Bot, update *models.Update) {
		if update.Message == nil {
			return
		}
		chatID := update.Message.Chat.ID
		params := &bot.SendMessageParams{
			ChatID: chatID,
			Text:   update.Message.Text,
		}
		if _, err := b.SendMessage(ctx, params); err != nil {
			logger.Error("send message failed", "chat_id", chatID, "err", err)
		}
	}
	return closure
}
