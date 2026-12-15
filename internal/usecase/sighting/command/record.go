package command

import entity "github.com/m7medvision/falsefloor/internal/entity/sighting"

type Writer interface {
	Record(item entity.Sighting) error
}

type Command struct {
	Log Writer
}

func (c Command) Record(item entity.Sighting) error {
	if c.Log == nil {
		return nil
	}
	return c.Log.Record(item)
}
