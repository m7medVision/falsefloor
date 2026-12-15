package app

import (
	"context"

	staffentity "honeypot_golang/internal/entity/staff"
	staffrepo "honeypot_golang/internal/repo/staff"
	honeypotusecase "honeypot_golang/internal/usecase/honeypot"
)

type lookupStore struct {
	real  staffrepo.Store
	bait  staffrepo.Store
	guard honeypotusecase.Guard
}

func (s lookupStore) Create(ctx context.Context, person staffentity.Staff) (staffentity.Staff, error) {
	return s.real.Create(ctx, person)
}

func (s lookupStore) Save(ctx context.Context, person staffentity.Staff, loadedVersion int64) (staffentity.Staff, error) {
	return s.real.Save(ctx, person, loadedVersion)
}

func (s lookupStore) Get(ctx context.Context, id staffentity.ID) (staffentity.Staff, error) {
	return s.real.Get(ctx, id)
}

func (s lookupStore) Empty(ctx context.Context) (bool, error) {
	return s.real.Empty(ctx)
}

func (s lookupStore) List(ctx context.Context, query string) ([]staffentity.Staff, error) {
	triggered, err := s.guard.Check(query)
	if err != nil {
		return nil, err
	}
	if triggered {
		return s.bait.List(ctx, "")
	}
	return s.real.List(ctx, query)
}
