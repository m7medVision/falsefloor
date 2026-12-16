package command

import (
	"context"
	"fmt"

	staffentity "github.com/m7medvision/falsefloor/internal/entity/staff"
	staffrepo "github.com/m7medvision/falsefloor/internal/repo/staff"
)

type CreateStaff struct {
	Name string
	Role string
	Note string
}

type CreateStaffHandler struct {
	Staff staffrepo.Writer
}

func (h CreateStaffHandler) Handle(ctx context.Context, cmd CreateStaff) (staffentity.Staff, error) {
	person, err := staffentity.New(cmd.Name, cmd.Role, cmd.Note)
	if err != nil {
		return staffentity.Staff{}, fmt.Errorf("CreateStaff: %w", err)
	}

	created, err := h.Staff.Create(ctx, person)
	if err != nil {
		return staffentity.Staff{}, fmt.Errorf("CreateStaff - Staff.Create: %w", err)
	}

	return created, nil
}
