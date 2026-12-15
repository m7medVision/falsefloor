package staff

import (
	"context"

	entity "honeypot_golang/internal/entity/staff"
)

type Store interface {
	Create(ctx context.Context, person entity.Staff) (entity.Staff, error)
	Save(ctx context.Context, person entity.Staff, loadedVersion int64) (entity.Staff, error)
	Get(ctx context.Context, id entity.ID) (entity.Staff, error)
	List(ctx context.Context, query string) ([]entity.Staff, error)
	Empty(ctx context.Context) (bool, error)
}
