package seed

import (
	"context"
	"fmt"

	decoyseed "github.com/m7medvision/falsefloor/internal/seed/decoy"
	staffseed "github.com/m7medvision/falsefloor/internal/seed/staff"
	decoyusecase "github.com/m7medvision/falsefloor/internal/usecase/decoy"
	staffusecase "github.com/m7medvision/falsefloor/internal/usecase/staff"
)

type Env struct {
	Staff staffusecase.UseCases
	Decoy decoyusecase.UseCases
}

type Seeder struct {
	Name string
	Run  func(context.Context, Env) error
}

func All() []Seeder {
	return []Seeder{
		{Name: "staff", Run: func(ctx context.Context, env Env) error {
			return staffseed.Run(ctx, env.Staff)
		}},
		{Name: "decoy", Run: func(ctx context.Context, env Env) error {
			return decoyseed.Run(ctx, env.Decoy)
		}},
	}
}

func Run(ctx context.Context, env Env, seeders []Seeder) error {
	for _, s := range seeders {
		if err := s.Run(ctx, env); err != nil {
			return fmt.Errorf("seed - %s: %w", s.Name, err)
		}
	}

	return nil
}
