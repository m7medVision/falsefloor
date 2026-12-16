package staff

import (
	"context"

	staffentity "github.com/m7medvision/falsefloor/internal/entity/staff"
)

type Writer interface {
	Create(ctx context.Context, person staffentity.Staff) (staffentity.Staff, error)
	Save(ctx context.Context, person staffentity.Staff, loadedVersion int64) (staffentity.Staff, error)
	Load(ctx context.Context, id staffentity.ID) (staffentity.Staff, error)
}

type Reader interface {
	Get(ctx context.Context, id staffentity.ID) (staffentity.Staff, error)
	List(ctx context.Context, text string) ([]staffentity.Staff, error)
}
