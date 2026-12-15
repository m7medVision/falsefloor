package honeypot

import (
	"context"

	entity "honeypot_golang/internal/entity/honeypot"
)

type Detector interface {
	Detect(input string) ([]entity.Match, error)
}

type Decoy interface {
	Lookup(ctx context.Context, input string) ([]entity.Record, error)
}
