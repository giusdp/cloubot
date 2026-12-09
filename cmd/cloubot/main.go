package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/giusdp/cloubot/internal/bot"
	"github.com/giusdp/cloubot/internal/config"
	"github.com/giusdp/cloubot/internal/logging"
	"github.com/giusdp/cloubot/internal/web"
	"golang.org/x/sync/errgroup"
)

func main() {
	if err := run(); err != nil {
		slog.Error("fatal", "err", err)
		os.Exit(1)
	}
	slog.Info("shut down cleanly")
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	logger := logging.ConfigureLogger(os.Stdout, cfg.LogLevel, cfg.LogFormat)
	slog.SetDefault(logger)

	b, err := bot.New(cfg.TelegramToken, logger)
	if err != nil {
		return fmt.Errorf("create bot: %w", err)
	}

	srv := web.NewServer(cfg.HTTPAddr, logger)

	g, ctx := errgroup.WithContext(ctx)

	g.Go(func() error {
		logger.Info("bot started")
		b.Start(ctx)
		logger.Info("bot stopped")
		return nil
	})

	g.Go(func() error {
		return srv.Run(ctx)
	})

	return g.Wait()
}
