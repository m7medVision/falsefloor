package app

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"github.com/m7medvision/falsefloor/config"
	"github.com/m7medvision/falsefloor/pkg/antdb"
)

type bootstrap struct {
	l  *slog.Logger
	db *antdb.DB
}

func newBootstrap(ctx context.Context, cfg *config.Config) (*bootstrap, error) {
	l := newLogger(cfg.Log.Level)

	db, err := antdb.Open(ctx, cfg.SQLite.Path)
	if err != nil {
		return nil, fmt.Errorf("antdb.Open: %w", err)
	}

	return &bootstrap{l: l, db: db}, nil
}

func (b *bootstrap) close() {
	b.db.Close()
}

func newLogger(level string) *slog.Logger {
	var lvl slog.Level
	if err := lvl.UnmarshalText([]byte(level)); err != nil {
		lvl = slog.LevelInfo
	}

	return slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: lvl}))
}
