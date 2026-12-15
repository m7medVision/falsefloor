package query

import (
	"context"

	entity "github.com/m7medvision/falsefloor/internal/entity/staff"
	repo "github.com/m7medvision/falsefloor/internal/repo/staff"
)

type Queries struct {
	Repo repo.Store
}

func (q Queries) Get(ctx context.Context, id entity.ID) (entity.Staff, error) {
	return q.Repo.Get(ctx, id)
}

func (q Queries) List(ctx context.Context, text string) ([]entity.Staff, error) {
	return q.Repo.List(ctx, text)
}
