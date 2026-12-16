package query

import (
	"context"
	"fmt"

	staffentity "github.com/m7medvision/falsefloor/internal/entity/staff"
	staffrepo "github.com/m7medvision/falsefloor/internal/repo/staff"
)

type GetStaff struct {
	ID staffentity.ID
}

type GetStaffHandler struct {
	Staff staffrepo.Reader
}

func (h GetStaffHandler) Handle(ctx context.Context, q GetStaff) (staffentity.Staff, error) {
	person, err := h.Staff.Get(ctx, q.ID)
	if err != nil {
		return staffentity.Staff{}, fmt.Errorf("GetStaff - Staff.Get: %w", err)
	}

	return person, nil
}
