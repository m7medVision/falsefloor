package command

import (
	"context"

	entity "honeypot_golang/internal/entity/staff"
	entitycommand "honeypot_golang/internal/entity/staff/command"
	repo "honeypot_golang/internal/repo/staff"
)

type Commands struct {
	Repo repo.Writer
}

func (c Commands) Create(ctx context.Context, name, role, note string) (entitycommand.Staff, error) {
	person, err := entitycommand.New(name, role, note)
	if err != nil {
		return entitycommand.Staff{}, err
	}
	return c.Repo.Create(ctx, person)
}

func (c Commands) Edit(ctx context.Context, id entity.ID, role, note string, version int64) (entitycommand.Staff, error) {
	person, err := c.Repo.Load(ctx, id)
	if err != nil {
		return entitycommand.Staff{}, err
	}
	if person.Version != version {
		return entitycommand.Staff{}, entity.ErrConflict
	}
	next, err := person.Edit(role, note)
	if err != nil {
		return entitycommand.Staff{}, err
	}
	return c.Repo.Save(ctx, next, version)
}

func (c Commands) Confirm(ctx context.Context, id entity.ID, version int64) (entitycommand.Staff, error) {
	person, err := c.Repo.Load(ctx, id)
	if err != nil {
		return entitycommand.Staff{}, err
	}
	if person.Version != version {
		return entitycommand.Staff{}, entity.ErrConflict
	}
	next, err := person.Confirm()
	if err != nil {
		return entitycommand.Staff{}, err
	}
	return c.Repo.Save(ctx, next, version)
}

func (c Commands) Leave(ctx context.Context, id entity.ID, version int64) (entitycommand.Staff, error) {
	person, err := c.Repo.Load(ctx, id)
	if err != nil {
		return entitycommand.Staff{}, err
	}
	if person.Version != version {
		return entitycommand.Staff{}, entity.ErrConflict
	}
	next, err := person.MarkLeft()
	if err != nil {
		return entitycommand.Staff{}, err
	}
	return c.Repo.Save(ctx, next, version)
}
