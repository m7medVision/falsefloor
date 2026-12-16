package command

import (
	"context"
	"fmt"

	staffentity "github.com/m7medvision/falsefloor/internal/entity/staff"
	staffrepo "github.com/m7medvision/falsefloor/internal/repo/staff"
)

type EditStaff struct {
	ID      staffentity.ID
	Role    string
	Note    string
	Version int64
}

type EditStaffHandler struct {
	Staff staffrepo.Writer
}

func (h EditStaffHandler) Handle(ctx context.Context, cmd EditStaff) (staffentity.Staff, error) {
	person, err := loadAt(ctx, h.Staff, cmd.ID, cmd.Version)
	if err != nil {
		return staffentity.Staff{}, fmt.Errorf("EditStaff - loadAt: %w", err)
	}

	next, err := person.Edit(cmd.Role, cmd.Note)
	if err != nil {
		return staffentity.Staff{}, fmt.Errorf("EditStaff: %w", err)
	}

	saved, err := h.Staff.Save(ctx, next, cmd.Version)
	if err != nil {
		return staffentity.Staff{}, fmt.Errorf("EditStaff - Staff.Save: %w", err)
	}

	return saved, nil
}
