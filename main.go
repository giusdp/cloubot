package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"

	"github.com/go-telegram/bot"
)

// Send any text message to the bot after the bot has been started

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	logger := configureLogger()

	opts := []bot.Option{
		bot.WithDefaultHandler(echoHandler(logger)),
		bot.WithMiddlewares(recoverMiddleware(logger), loggingMiddleware(logger)),
		bot.WithErrorsHandler(func(err error) { logger.Error("bot error", "err", err) }),
		bot.WithDebugHandler(func(format string, args ...any) { logger.Debug(fmt.Sprintf(format, args...)) }),
		// bot.WithDebug(),
	}
	b, err := bot.New(token(), opts...)
	if err != nil {
		panic(err)
	}

	logger.Info("Cloubot started")
	b.Start(ctx)
}

func token() string {
	token, ok := os.LookupEnv("TELEGRAM_TOKEN") // ok tells you if it was set at all
	if !ok {
		log.Fatal("TELEGRAM_TOKEN not set")
	}
	return token
}
