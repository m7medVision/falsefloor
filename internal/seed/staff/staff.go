package staff

import (
	"context"

	entity "honeypot_golang/internal/entity/staff"
	repo "honeypot_golang/internal/repo/staff"
)

type step func(entity.Staff) (entity.Staff, error)

func Ensure(ctx context.Context, store repo.Store) error {
	empty, err := store.Empty(ctx)
	if err != nil || !empty {
		return err
	}
	if err := add(ctx, store, "Ada North", "Clerk", "Front desk"); err != nil {
		return err
	}
	if err := add(ctx, store, "Ben West", "Keeper", "Store room", entity.Staff.Confirm); err != nil {
		return err
	}
	return add(ctx, store, "Cy East", "Auditor", "Year end", entity.Staff.Confirm, entity.Staff.MarkLeft)
}

func EnsureHoneypot(ctx context.Context, store repo.Store) error {
	empty, err := store.Empty(ctx)
	if err != nil || !empty {
		return err
	}
	if err := add(ctx, store, "Ada Bait", "Clerk", "Front desk"); err != nil {
		return err
	}
	if err := add(ctx, store, "Ben Bait", "Keeper", "Store room", entity.Staff.Confirm); err != nil {
		return err
	}
	return add(ctx, store, "Cy Bait", "Auditor", "Year end", entity.Staff.Confirm, entity.Staff.MarkLeft)
}

func add(ctx context.Context, store repo.Store, name, role, note string, steps ...step) error {
	person, err := entity.New(name, role, note)
	if err != nil {
		return err
	}
	for _, apply := range steps {
		person, err = apply(person)
		if err != nil {
			return err
		}
	}
	_, err = store.Create(ctx, person)
	return err
}
