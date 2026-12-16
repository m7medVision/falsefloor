package query

import (
	"context"
	"fmt"

	staffentity "github.com/m7medvision/falsefloor/internal/entity/staff"
	staffrepo "github.com/m7medvision/falsefloor/internal/repo/staff"
)

type ListStaff struct {
	Text string
}

type ListStaffHandler struct {
	Staff staffrepo.Reader
}

func (h ListStaffHandler) Handle(ctx context.Context, q ListStaff) ([]staffentity.Staff, error) {
	people, err := h.Staff.List(ctx, q.Text)
	if err != nil {
		return nil, fmt.Errorf("ListStaff - Staff.List: %w", err)
	}

	return people, nil
}
