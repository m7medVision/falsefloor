package honeypot

import (
	"context"

	entityhoneypot "honeypot_golang/internal/entity/honeypot"
	entitysighting "honeypot_golang/internal/entity/sighting"
	repo "honeypot_golang/internal/repo/honeypot"
)

type Writer interface {
	Record(item entitysighting.Sighting) error
}

type Guard struct {
	Detector  repo.Detector
	Decoy     repo.Decoy
	Sightings Writer
}

type Result struct {
	Triggered bool
	Records   []entityhoneypot.Record
}

func (g Guard) Lookup(ctx context.Context, input string) (Result, error) {
	matches, err := g.Detector.Detect(input)
	if err != nil {
		return Result{}, err
	}
	for _, match := range matches {
		if err := g.Sightings.Record(entitysighting.Sighting{
			RuleID:  match.RuleID,
			Message: match.Message,
		}); err != nil {
			return Result{}, err
		}
	}
	if len(matches) == 0 {
		return Result{}, nil
	}
	records, err := g.Decoy.Lookup(ctx, input)
	if err != nil {
		return Result{}, err
	}
	return Result{Triggered: true, Records: records}, nil
}
