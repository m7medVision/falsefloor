package command

import (
	"context"

	staffentity "github.com/m7medvision/falsefloor/internal/entity/staff"
	staffrepo "github.com/m7medvision/falsefloor/internal/repo/staff"
)

type Handlers struct {
	Create  CreateStaffHandler
	Edit    EditStaffHandler
	Confirm ConfirmStaffHandler
	Leave   LeaveStaffHandler
}

func loadAt(ctx context.Context, store staffrepo.Writer, id staffentity.ID, version int64) (staffentity.Staff, error) {
	person, err := store.Load(ctx, id)
	if err != nil {
		return staffentity.Staff{}, err
	}

	if person.Version != version {
		return staffentity.Staff{}, staffentity.ErrConflict
	}

	return person, nil
}
