package command

import (
	"context"
	"fmt"

	decoyentity "github.com/m7medvision/falsefloor/internal/entity/decoy"
	decoyrepo "github.com/m7medvision/falsefloor/internal/repo/decoy"
)

type SeedCatalog struct {
	Users       []decoyentity.User
	Config      []decoyentity.ConfigEntry
	LegacyStaff []decoyentity.LegacyStaff
}

type SeedCatalogHandler struct {
	Reader decoyrepo.Reader
	Writer decoyrepo.Writer
}

func (h SeedCatalogHandler) Handle(ctx context.Context, cmd SeedCatalog) error {
	users, err := h.Reader.Users(ctx)
	if err != nil {
		return fmt.Errorf("SeedCatalog - Reader.Users: %w", err)
	}

	if len(users) == 0 {
		if err = h.Writer.AddUsers(ctx, cmd.Users); err != nil {
			return fmt.Errorf("SeedCatalog - Writer.AddUsers: %w", err)
		}
	}

	config, err := h.Reader.Config(ctx)
	if err != nil {
		return fmt.Errorf("SeedCatalog - Reader.Config: %w", err)
	}

	if len(config) == 0 {
		if err = h.Writer.AddConfig(ctx, cmd.Config); err != nil {
			return fmt.Errorf("SeedCatalog - Writer.AddConfig: %w", err)
		}
	}

	legacy, err := h.Reader.LegacyStaff(ctx)
	if err != nil {
		return fmt.Errorf("SeedCatalog - Reader.LegacyStaff: %w", err)
	}

	if len(legacy) == 0 {
		if err = h.Writer.AddLegacyStaff(ctx, cmd.LegacyStaff); err != nil {
			return fmt.Errorf("SeedCatalog - Writer.AddLegacyStaff: %w", err)
		}
	}

	return nil
}
