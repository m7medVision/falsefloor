package honeypot

import (
	entitysighting "honeypot_golang/internal/entity/sighting"
	repo "honeypot_golang/internal/repo/honeypot"
)

type Writer interface {
	Record(item entitysighting.Sighting) error
}

type Guard struct {
	Detector  repo.Detector
	Sightings Writer
}

func (g Guard) Check(input string) (bool, error) {
	matches, err := g.Detector.Detect(input)
	if err != nil {
		return false, err
	}
	for _, match := range matches {
		if err := g.Sightings.Record(entitysighting.Sighting{
			RuleID:  match.RuleID,
			Message: match.Message,
		}); err != nil {
			return false, err
		}
	}
	return len(matches) > 0, nil
}
