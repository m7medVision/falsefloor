package command

import (
	entityhoneypot "honeypot_golang/internal/entity/honeypot"
	entitysighting "honeypot_golang/internal/entity/sighting"
)

type Writer interface {
	Record(item entitysighting.Sighting) error
}

type Command struct {
	Sightings Writer
}

func (c Command) Record(matches []entityhoneypot.Match) error {
	for _, match := range matches {
		if err := c.Sightings.Record(entitysighting.Sighting{
			RuleID:  match.RuleID,
			Message: match.Message,
		}); err != nil {
			return err
		}
	}
	return nil
}
