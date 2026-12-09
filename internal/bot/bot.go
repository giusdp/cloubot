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

func New(token, miniAppURL string, logger *slog.Logger) (*Bot, error) {
	return newBot(token, miniAppURL, logger)
}

func newBot(token, miniAppURL string, logger *slog.Logger, extra ...tgbot.Option) (*Bot, error) {
	opts := append([]tgbot.Option{
		tgbot.WithDefaultHandler(ignoreUpdate),
		tgbot.WithMessageTextHandler("dashboard", tgbot.MatchTypeCommand, dashboardHandler(miniAppURL, logger)),
		tgbot.WithMiddlewares(logging.RecoverMiddleware(logger), logging.LoggingMiddleware(logger)),
		tgbot.WithErrorsHandler(func(err error) { logger.Error("bot error", "err", err) }),
	}, extra...)

	tg, err := tgbot.New(token, opts...)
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
