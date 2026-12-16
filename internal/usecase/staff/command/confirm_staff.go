package command

import (
	"context"
	"fmt"

	staffentity "github.com/m7medvision/falsefloor/internal/entity/staff"
	staffrepo "github.com/m7medvision/falsefloor/internal/repo/staff"
)

type ConfirmStaff struct {
	ID      staffentity.ID
	Version int64
}

type ConfirmStaffHandler struct {
	Staff staffrepo.Writer
}

func (h ConfirmStaffHandler) Handle(ctx context.Context, cmd ConfirmStaff) (staffentity.Staff, error) {
	person, err := loadAt(ctx, h.Staff, cmd.ID, cmd.Version)
	if err != nil {
		return staffentity.Staff{}, fmt.Errorf("ConfirmStaff - loadAt: %w", err)
	}

	next, err := person.Confirm()
	if err != nil {
		return staffentity.Staff{}, fmt.Errorf("ConfirmStaff: %w", err)
	}

	saved, err := h.Staff.Save(ctx, next, cmd.Version)
	if err != nil {
		return staffentity.Staff{}, fmt.Errorf("ConfirmStaff - Staff.Save: %w", err)
	}

	return saved, nil
}
