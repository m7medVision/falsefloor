package query

import (
	"context"

	entity "github.com/m7medvision/falsefloor/internal/entity/staff"
	entityquery "github.com/m7medvision/falsefloor/internal/entity/staff/query"
	repo "github.com/m7medvision/falsefloor/internal/repo/staff"
)

type Queries struct {
	Repo repo.Reader
}

func (q Queries) Get(ctx context.Context, id entity.ID) (entityquery.Staff, error) {
	return q.Repo.Get(ctx, id)
}

func (q Queries) List(ctx context.Context, text string) ([]entityquery.Staff, error) {
	return q.Repo.List(ctx, text)
}
