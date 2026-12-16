package staff

import (
	"context"

	entity "github.com/m7medvision/falsefloor/internal/entity/staff"
	entitycommand "github.com/m7medvision/falsefloor/internal/entity/staff/command"
	entityquery "github.com/m7medvision/falsefloor/internal/entity/staff/query"
)

type Writer interface {
	Create(ctx context.Context, person entitycommand.Staff) (entitycommand.Staff, error)
	Save(ctx context.Context, person entitycommand.Staff, loadedVersion int64) (entitycommand.Staff, error)
	Load(ctx context.Context, id entity.ID) (entitycommand.Staff, error)
}

type Reader interface {
	Get(ctx context.Context, id entity.ID) (entityquery.Staff, error)
	List(ctx context.Context, text string) ([]entityquery.Staff, error)
	Empty(ctx context.Context) (bool, error)
}

type Store interface {
	Writer
	Reader
}
