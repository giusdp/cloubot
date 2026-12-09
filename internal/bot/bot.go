package bot

import (
	"context"
	"log/slog"

	"github.com/giusdp/cloubot/internal/logging"
	tgbot "github.com/go-telegram/bot"
)

type Bot struct {
	tg     *tgbot.Bot
	logger *slog.Logger
}

func New(token string, logger *slog.Logger) (*Bot, error) {
	tg, err := tgbot.New(token,
		tgbot.WithDefaultHandler(EchoHandler(logger)),
		tgbot.WithMiddlewares(logging.RecoverMiddleware(logger), logging.LoggingMiddleware(logger)),
		tgbot.WithErrorsHandler(func(err error) { logger.Error("bot error", "err", err) }),
	)
	if err != nil {
		return nil, err
	}
	return &Bot{tg: tg, logger: logger}, nil
}

func (b *Bot) Run(ctx context.Context) error {
	b.logger.Info("bot started")
	b.tg.Start(ctx)
	b.logger.Info("bot stopped")
	return nil
}
