package query

import (
	"context"

	entity "honeypot_golang/internal/entity/honeypot"
	repo "honeypot_golang/internal/repo/honeypot"
)

type Queries struct {
	Detector repo.Detector
	Decoy    repo.Decoy
}

type Result struct {
	Triggered bool
	Matches   []entity.Match
	Records   []entity.Record
}

func (q Queries) Lookup(ctx context.Context, input string) (Result, error) {
	matches, err := q.Detector.Detect(input)
	if err != nil {
		return Result{}, err
	}
	if len(matches) == 0 {
		return Result{}, nil
	}
	records, err := q.Decoy.Lookup(ctx, input)
	if err != nil {
		return Result{}, err
	}
	return Result{Triggered: true, Matches: matches, Records: records}, nil
}
