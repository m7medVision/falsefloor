package staff

import (
	"context"

	entitycommand "honeypot_golang/internal/entity/staff/command"
	repo "honeypot_golang/internal/repo/staff"
)

func Ensure(ctx context.Context, store repo.Store) error {
	empty, err := store.Empty(ctx)
	if err != nil || !empty {
		return err
	}
	ada, err := entitycommand.New("Ada North", "Clerk", "Front desk")
	if err != nil {
		return err
	}
	if _, err := store.Create(ctx, ada); err != nil {
		return err
	}
	ben, err := entitycommand.New("Ben West", "Keeper", "Store room")
	if err != nil {
		return err
	}
	ben, err = ben.Confirm()
	if err != nil {
		return err
	}
	if _, err := store.Create(ctx, ben); err != nil {
		return err
	}
	cy, err := entitycommand.New("Cy East", "Auditor", "Year end")
	if err != nil {
		return err
	}
	cy, err = cy.Confirm()
	if err != nil {
		return err
	}
	cy, err = cy.MarkLeft()
	if err != nil {
		return err
	}
	_, err = store.Create(ctx, cy)
	return err
}
