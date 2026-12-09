package main

import (
	"context"
	"log"
	"log/slog"
	"os"
	"os/signal"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

// Send any text message to the bot after the bot has been started

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	logger := configureLogger()

	opts := []bot.Option{
		bot.WithDefaultHandler(handler),
	}

	b, err := bot.New(token(), opts...)
	if err != nil {
		panic(err)
	}

	logger.Info("Cloubot started")
	b.Start(ctx)
}

func handler(ctx context.Context, b *bot.Bot, update *models.Update) {
	b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: update.Message.Chat.ID,
		Text:   update.Message.Text,
	})
}

func token() string {
	token, ok := os.LookupEnv("TELEGRAM_TOKEN") // ok tells you if it was set at all
	if !ok {
		log.Fatal("TELEGRAM_TOKEN not set")
	}
	return token
}

func configureLogger() *slog.Logger {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	logger.Info("Logger initialized: ", "mode", "structured")
	return logger
}
