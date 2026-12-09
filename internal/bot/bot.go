package bot

import (
	"log/slog"

	"github.com/giusdp/cloubot/internal/logging"
	tgbot "github.com/go-telegram/bot"
)

func New(token string, logger *slog.Logger) (*tgbot.Bot, error) {
	return tgbot.New(token,
		tgbot.WithDefaultHandler(EchoHandler(logger)),
		tgbot.WithMiddlewares(logging.RecoverMiddleware(logger), logging.LoggingMiddleware(logger)),
		tgbot.WithErrorsHandler(func(err error) { logger.Error("bot error", "err", err) }),
	)
}
