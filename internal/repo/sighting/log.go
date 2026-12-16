package sighting

import (
	"fmt"
	"io"
	"sync"

	entity "github.com/m7medvision/falsefloor/internal/entity/sighting"
)

type Log struct {
	mu    sync.Mutex
	out   io.Writer
	items []entity.Sighting
}

func NewLog(out io.Writer) *Log {
	return &Log{out: out}
}

func (l *Log) Record(item entity.Sighting) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.items = append(l.items, item)
	if l.out != nil {
		_, err := fmt.Fprintf(l.out, "rule %d\n", item.RuleID)
		return err
	}
	return nil
}

func (l *Log) Items() []entity.Sighting {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]entity.Sighting, len(l.items))
	copy(out, l.items)
	return out
}
