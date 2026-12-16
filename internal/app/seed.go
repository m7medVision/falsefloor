package app

import (
	"context"
	"fmt"

	"github.com/m7medvision/falsefloor/config"
	"github.com/m7medvision/falsefloor/internal/seed"
)

func Seed(ctx context.Context, cfg *config.Config) error {
	b, err := newBootstrap(ctx, cfg)
	if err != nil {
		return fmt.Errorf("app - Seed: %w", err)
	}

	defer b.close()

	env := seed.Env{
		Staff: newStaffUseCases(b.db),
		Decoy: newDecoyUseCases(b.db),
	}

	if err = seed.Run(ctx, env, seed.All()); err != nil {
		return fmt.Errorf("app - Seed: %w", err)
	}

	return nil
}
