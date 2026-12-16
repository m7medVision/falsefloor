package staff

import (
	"context"
	"fmt"

	staffusecase "github.com/m7medvision/falsefloor/internal/usecase/staff"
	staffcommand "github.com/m7medvision/falsefloor/internal/usecase/staff/command"
	staffquery "github.com/m7medvision/falsefloor/internal/usecase/staff/query"
)

func Run(ctx context.Context, uc staffusecase.UseCases) error {
	existing, err := uc.Queries.List.Handle(ctx, staffquery.ListStaff{})
	if err != nil {
		return fmt.Errorf("seed staff - ListStaff: %w", err)
	}

	if len(existing) > 0 {
		return nil
	}

	if _, err = uc.Commands.Create.Handle(ctx, staffcommand.CreateStaff{
		Name: "Ada North",
		Role: "Clerk",
		Note: "Front desk",
	}); err != nil {
		return fmt.Errorf("seed staff - Ada: %w", err)
	}

	ben, err := uc.Commands.Create.Handle(ctx, staffcommand.CreateStaff{
		Name: "Ben West",
		Role: "Keeper",
		Note: "Store room",
	})
	if err != nil {
		return fmt.Errorf("seed staff - Ben: %w", err)
	}

	if _, err = uc.Commands.Confirm.Handle(ctx, staffcommand.ConfirmStaff{ID: ben.ID, Version: ben.Version}); err != nil {
		return fmt.Errorf("seed staff - Ben confirm: %w", err)
	}

	cy, err := uc.Commands.Create.Handle(ctx, staffcommand.CreateStaff{
		Name: "Cy East",
		Role: "Auditor",
		Note: "Year end",
	})
	if err != nil {
		return fmt.Errorf("seed staff - Cy: %w", err)
	}

	cy, err = uc.Commands.Confirm.Handle(ctx, staffcommand.ConfirmStaff{ID: cy.ID, Version: cy.Version})
	if err != nil {
		return fmt.Errorf("seed staff - Cy confirm: %w", err)
	}

	if _, err = uc.Commands.Leave.Handle(ctx, staffcommand.LeaveStaff{ID: cy.ID, Version: cy.Version}); err != nil {
		return fmt.Errorf("seed staff - Cy leave: %w", err)
	}

	return nil
}
