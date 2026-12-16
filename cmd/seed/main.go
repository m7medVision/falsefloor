package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/m7medvision/falsefloor/config"
	"github.com/m7medvision/falsefloor/internal/app"
)

func main() {
	l := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx, l)

	stop()

	if err != nil {
		l.Error("seed stopped", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, l *slog.Logger) error {
	cfg, err := config.NewConfig()
	if err != nil {
		return fmt.Errorf("config: %w", err)
	}

	if err = app.Seed(ctx, cfg); err != nil {
		return err
	}

	l.Info("seed complete", "database", cfg.SQLite.Path)

	return nil
}
