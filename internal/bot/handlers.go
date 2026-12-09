package bot

import (
	"context"
	"log/slog"

	tgbot "github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

func dashboardHandler(miniAppURL string, logger *slog.Logger) tgbot.HandlerFunc {
	return func(ctx context.Context, b *tgbot.Bot, update *models.Update) {
		chatID := update.Message.Chat.ID

		msg, err := b.SendMessage(ctx, &tgbot.SendMessageParams{
			ChatID: chatID,
			Text:   "📺 Cloubot Dashboard",
			ReplyMarkup: &models.InlineKeyboardMarkup{
				InlineKeyboard: [][]models.InlineKeyboardButton{{{Text: "Open dashboard", URL: miniAppURL}}},
			},
		})
		if err != nil {
			logger.Error("send dashboard message failed", "chat_id", chatID, "err", err)
			return
		}

		_, err = b.PinChatMessage(ctx, &tgbot.PinChatMessageParams{
			ChatID:              chatID,
			MessageID:           msg.ID,
			DisableNotification: true,
		})
		if err != nil {
			logger.Error("pin dashboard message failed", "chat_id", chatID, "err", err)
		}
	}
}

func ignoreUpdate(context.Context, *tgbot.Bot, *models.Update) {}
