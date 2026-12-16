package query

import (
	"context"
	"fmt"
	"time"

	decoyentity "github.com/m7medvision/falsefloor/internal/entity/decoy"
	decoyrepo "github.com/m7medvision/falsefloor/internal/repo/decoy"
)

type GetConfig struct {
	ClientIP  string
	UserAgent string
}

type GetConfigHandler struct {
	Reader decoyrepo.Reader
	Hits   decoyrepo.Writer
}

func (h GetConfigHandler) Handle(ctx context.Context, q GetConfig) ([]decoyentity.ConfigEntry, error) {
	hit := decoyentity.Hit{
		Endpoint:  "debug-env",
		Method:    "GET",
		ClientIP:  q.ClientIP,
		UserAgent: q.UserAgent,
		At:        time.Now().UTC(),
	}

	if err := h.Hits.RecordHit(ctx, hit); err != nil {
		return nil, fmt.Errorf("GetConfig - Hits.RecordHit: %w", err)
	}

	entries, err := h.Reader.Config(ctx)
	if err != nil {
		return nil, fmt.Errorf("GetConfig - Reader.Config: %w", err)
	}

	return entries, nil
}
