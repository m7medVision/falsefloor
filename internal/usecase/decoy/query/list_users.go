package query

import (
	"context"
	"fmt"
	"time"

	decoyentity "github.com/m7medvision/falsefloor/internal/entity/decoy"
	decoyrepo "github.com/m7medvision/falsefloor/internal/repo/decoy"
)

type ListUsers struct {
	ClientIP  string
	UserAgent string
}

type ListUsersHandler struct {
	Reader decoyrepo.Reader
	Hits   decoyrepo.Writer
}

func (h ListUsersHandler) Handle(ctx context.Context, q ListUsers) ([]decoyentity.User, error) {
	hit := decoyentity.Hit{
		Endpoint:  "admin-users",
		Method:    "GET",
		ClientIP:  q.ClientIP,
		UserAgent: q.UserAgent,
		At:        time.Now().UTC(),
	}

	if err := h.Hits.RecordHit(ctx, hit); err != nil {
		return nil, fmt.Errorf("ListUsers - Hits.RecordHit: %w", err)
	}

	users, err := h.Reader.Users(ctx)
	if err != nil {
		return nil, fmt.Errorf("ListUsers - Reader.Users: %w", err)
	}

	return users, nil
}
