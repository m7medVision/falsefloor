package query

import (
	"context"
	"fmt"
	"time"

	decoyentity "github.com/m7medvision/falsefloor/internal/entity/decoy"
	decoyrepo "github.com/m7medvision/falsefloor/internal/repo/decoy"
)

type ListLegacyStaff struct {
	ClientIP  string
	UserAgent string
}

type ListLegacyStaffHandler struct {
	Reader decoyrepo.Reader
	Hits   decoyrepo.Writer
}

func (h ListLegacyStaffHandler) Handle(ctx context.Context, q ListLegacyStaff) ([]decoyentity.LegacyStaff, error) {
	hit := decoyentity.Hit{
		Endpoint:  "legacy-staff",
		Method:    "GET",
		ClientIP:  q.ClientIP,
		UserAgent: q.UserAgent,
		At:        time.Now().UTC(),
	}

	if err := h.Hits.RecordHit(ctx, hit); err != nil {
		return nil, fmt.Errorf("ListLegacyStaff - Hits.RecordHit: %w", err)
	}

	people, err := h.Reader.LegacyStaff(ctx)
	if err != nil {
		return nil, fmt.Errorf("ListLegacyStaff - Reader.LegacyStaff: %w", err)
	}

	return people, nil
}
