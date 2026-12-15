package query

import (
	"context"

	entity "honeypot_golang/internal/entity/staff"
	repo "honeypot_golang/internal/repo/staff"
)

type Queries struct {
	Repo repo.Reader
}

func (q Queries) Get(ctx context.Context, id entity.ID) (entity.Staff, error) {
	return q.Repo.Get(ctx, id)
}

func (q Queries) List(ctx context.Context, text string) ([]entity.Staff, error) {
	return q.Repo.List(ctx, text)
}
