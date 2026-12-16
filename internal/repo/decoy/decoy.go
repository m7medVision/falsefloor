package decoy

import (
	"context"

	decoyentity "github.com/m7medvision/falsefloor/internal/entity/decoy"
)

type Reader interface {
	Users(ctx context.Context) ([]decoyentity.User, error)
	Config(ctx context.Context) ([]decoyentity.ConfigEntry, error)
	LegacyStaff(ctx context.Context) ([]decoyentity.LegacyStaff, error)
}

type Writer interface {
	RecordHit(ctx context.Context, hit decoyentity.Hit) error
	AddUsers(ctx context.Context, users []decoyentity.User) error
	AddConfig(ctx context.Context, entries []decoyentity.ConfigEntry) error
	AddLegacyStaff(ctx context.Context, people []decoyentity.LegacyStaff) error
}
