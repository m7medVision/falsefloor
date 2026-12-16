package command

import (
	"context"
	"fmt"

	staffentity "github.com/m7medvision/falsefloor/internal/entity/staff"
	staffrepo "github.com/m7medvision/falsefloor/internal/repo/staff"
)

type LeaveStaff struct {
	ID      staffentity.ID
	Version int64
}

type LeaveStaffHandler struct {
	Staff staffrepo.Writer
}

func (h LeaveStaffHandler) Handle(ctx context.Context, cmd LeaveStaff) (staffentity.Staff, error) {
	person, err := loadAt(ctx, h.Staff, cmd.ID, cmd.Version)
	if err != nil {
		return staffentity.Staff{}, fmt.Errorf("LeaveStaff - loadAt: %w", err)
	}

	next, err := person.MarkLeft()
	if err != nil {
		return staffentity.Staff{}, fmt.Errorf("LeaveStaff: %w", err)
	}

	saved, err := h.Staff.Save(ctx, next, cmd.Version)
	if err != nil {
		return staffentity.Staff{}, fmt.Errorf("LeaveStaff - Staff.Save: %w", err)
	}

	return saved, nil
}
