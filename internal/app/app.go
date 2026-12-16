package app

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/m7medvision/falsefloor/config"
	"github.com/m7medvision/falsefloor/pkg/antdb"
)

func Run(ctx context.Context, cfg *config.Config) error {
	b, err := newBootstrap(ctx, cfg)
	if err != nil {
		return fmt.Errorf("app - Run: %w", err)
	}

	defer b.close()

	d := &deps{cfg: cfg, db: b.db, l: b.l}
	server := newHTTPServer(cfg.HTTP.Addr(), newHTTPHandler(cfg, d))

	if err = serveHTTP(ctx, server, _shutdownTimeout, b.l); err != nil {
		return fmt.Errorf("app - Run: %w", err)
	}

	return nil
}

type deps struct {
	cfg *config.Config
	db  *antdb.DB
	l   *slog.Logger
}
