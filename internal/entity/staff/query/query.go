package query

import (
	"time"

	entity "github.com/m7medvision/falsefloor/internal/entity/staff"
)

type Staff struct {
	ID        entity.ID
	Name      string
	Role      string
	Note      string
	Status    entity.Status
	Version   int64
	CreatedAt time.Time
	UpdatedAt time.Time
}
