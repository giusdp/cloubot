package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/giusdp/cloubot/internal/arr"
	"github.com/giusdp/cloubot/internal/bot"
	"github.com/giusdp/cloubot/internal/broker"
	"github.com/giusdp/cloubot/internal/config"
	"github.com/giusdp/cloubot/internal/logging"
	"github.com/giusdp/cloubot/internal/poller"
	"github.com/giusdp/cloubot/internal/web"
	"github.com/giusdp/cloubot/miniapp"
	"golang.org/x/sync/errgroup"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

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
	logger.Info("starting cloubot", "version", version)

	b, err := bot.New(cfg.TelegramToken, cfg.MiniAppURL, logger)
	if err != nil {
		return fmt.Errorf("create bot: %w", err)
	}

	brk, err := broker.New(ctx)
	if err != nil {
		return fmt.Errorf("start broker: %w", err)
	}
	defer func() {
		if err := brk.Close(); err != nil {
			logger.Error("close broker", "err", err)
		}
	}()

	feeds, err := arr.NewFeeds(cfg.Radarr, cfg.Sonarr)
	if err != nil {
		return err
	}

	g, ctx := errgroup.WithContext(ctx)

	webFeeds := make([]web.Feed, 0, len(feeds))
	for _, f := range feeds {
		webFeeds = append(webFeeds, web.Feed{Name: f.Name, Title: f.Title})
		p := poller.New(f.Source, brk, f.Name, cfg.PollInterval, logger)
		g.Go(func() error { return p.Run(ctx) })
	}

	srv := web.NewServer(web.Options{
		Addr:     cfg.HTTPAddr,
		Static:   miniapp.FS(),
		Watcher:  brk,
		Feeds:    webFeeds,
		BotToken: cfg.TelegramToken,
		Members:  b.Members(cfg.GroupChatID),
	}, logger)
	g.Go(func() error { return b.Run(ctx) })
	g.Go(func() error { return srv.Run(ctx) })

	return g.Wait()
}
