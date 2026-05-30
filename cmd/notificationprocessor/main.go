package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/rs/zerolog/log"

	"test-task-inv/internal/app/notificationprocessor"
	"test-task-inv/internal/config"
	"test-task-inv/internal/logger"
)

type rrr interface {
	Register() error
	Resolve(ctx context.Context) error
	Release() error
}

func handleSignals(app rrr, cancel context.CancelFunc) {
	done := make(chan os.Signal, 1)
	signal.Notify(done, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)

	for range done {
		log.Info().Msg("shutting down...")
		cancel()
		if err := app.Release(); err != nil {
			log.Error().Err(err).Msg("an error occurred during shutdown")
			os.Exit(1)
		}
		log.Info().Msg("shutdown complete")
		os.Exit(0)
	}
}

func main() {
	log.Logger = logger.New()

	cfg, err := config.Load()
	if err != nil {
		log.Fatal().Err(err).Msg("failed to load config")
	}

	ctx, cancel := context.WithCancel(context.Background())
	var app rrr
	app = notificationprocessor.NewApp(cfg)

	go handleSignals(app, cancel)

	if err := app.Register(); err != nil {
		log.Fatal().Err(err).Msg("register failed")
	}

	log.Info().Msg("initialized successfully")
	if err := app.Resolve(ctx); err != nil {
		log.Fatal().Err(err).Msg("resolve failed")
	}
}
