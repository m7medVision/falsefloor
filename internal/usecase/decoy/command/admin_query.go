package command

import (
	"context"
	"fmt"
	"time"

	decoyentity "github.com/m7medvision/falsefloor/internal/entity/decoy"
	decoyrepo "github.com/m7medvision/falsefloor/internal/repo/decoy"
)

type AdminQuery struct {
	ClientIP  string
	UserAgent string
}

type AdminQueryHandler struct {
	Hits decoyrepo.Writer
}

func (h AdminQueryHandler) Handle(ctx context.Context, cmd AdminQuery) (decoyentity.QueryResult, error) {
	hit := decoyentity.Hit{
		Endpoint:  "admin-query",
		Method:    "POST",
		ClientIP:  cmd.ClientIP,
		UserAgent: cmd.UserAgent,
		At:        time.Now().UTC(),
	}

	if err := h.Hits.RecordHit(ctx, hit); err != nil {
		return decoyentity.QueryResult{}, fmt.Errorf("AdminQuery - Hits.RecordHit: %w", err)
	}

	return decoyentity.NewQueryResult(), nil
}
