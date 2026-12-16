package decoy

import (
	"context"
	"fmt"

	decoyentity "github.com/m7medvision/falsefloor/internal/entity/decoy"
	decoyusecase "github.com/m7medvision/falsefloor/internal/usecase/decoy"
	decoycommand "github.com/m7medvision/falsefloor/internal/usecase/decoy/command"
)

func Run(ctx context.Context, uc decoyusecase.UseCases) error {
	err := uc.Commands.Seed.Handle(ctx, decoycommand.SeedCatalog{
		Users: []decoyentity.User{
			{Username: "admin", Role: "admin", Email: "admin@falsefloor.local"},
			{Username: "deploy", Role: "deploy", Email: "deploy@falsefloor.local"},
			{Username: "backup", Role: "backup", Email: "backup@falsefloor.local"},
		},
		Config: []decoyentity.ConfigEntry{
			{Key: "DB_HOST", Value: "db.internal.local"},
			{Key: "DB_USER", Value: "falsefloor"},
			{Key: "DB_PASSWORD", Value: "not-a-real-password"},
			{Key: "SECRET_KEY", Value: "sk_test_fake_0000"},
			{Key: "ADMIN_EMAIL", Value: "admin@falsefloor.local"},
			{Key: "DEBUG", Value: "true"},
		},
		LegacyStaff: []decoyentity.LegacyStaff{
			{Name: "Ada Bait", Role: "Clerk", Note: "Front desk", Status: "probation"},
			{Name: "Ben Bait", Role: "Keeper", Note: "Store room", Status: "active"},
			{Name: "Cy Bait", Role: "Auditor", Note: "Year end", Status: "left"},
		},
	})
	if err != nil {
		return fmt.Errorf("seed decoy - SeedCatalog: %w", err)
	}

	return nil
}
