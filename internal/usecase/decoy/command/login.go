package command

import (
	"context"
	"fmt"
	"time"

	decoyentity "github.com/m7medvision/falsefloor/internal/entity/decoy"
	decoyrepo "github.com/m7medvision/falsefloor/internal/repo/decoy"
)

type Login struct {
	Username  string
	ClientIP  string
	UserAgent string
}

type LoginHandler struct {
	Hits decoyrepo.Writer
}

func (h LoginHandler) Handle(ctx context.Context, cmd Login) (decoyentity.Session, error) {
	hit := decoyentity.Hit{
		Endpoint:  "login",
		Method:    "POST",
		ClientIP:  cmd.ClientIP,
		UserAgent: cmd.UserAgent,
		Username:  cmd.Username,
		At:        time.Now().UTC(),
	}

	if err := h.Hits.RecordHit(ctx, hit); err != nil {
		return decoyentity.Session{}, fmt.Errorf("Login - Hits.RecordHit: %w", err)
	}

	return decoyentity.NewSession(cmd.Username), nil
}
