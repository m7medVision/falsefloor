package command

import (
	"errors"
	"testing"

	entityhoneypot "honeypot_golang/internal/entity/honeypot"
	entitysighting "honeypot_golang/internal/entity/sighting"
)

type fakeWriter struct {
	items []entitysighting.Sighting
	err   error
}

func (f *fakeWriter) Record(item entitysighting.Sighting) error {
	if f.err != nil {
		return f.err
	}
	f.items = append(f.items, item)
	return nil
}

func TestRecordWritesEachMatch(t *testing.T) {
	writer := &fakeWriter{}
	commands := Command{Sightings: writer}
	err := commands.Record([]entityhoneypot.Match{
		{RuleID: 942100, Message: "libinjection"},
		{RuleID: 942160, Message: "sleep"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(writer.items) != 2 || writer.items[0].RuleID != 942100 || writer.items[1].RuleID != 942160 {
		t.Fatalf("%+v", writer.items)
	}
}

func TestRecordReturnsWriterError(t *testing.T) {
	failure := errors.New("write")
	commands := Command{Sightings: &fakeWriter{err: failure}}
	err := commands.Record([]entityhoneypot.Match{{RuleID: 942100}})
	if !errors.Is(err, failure) {
		t.Fatalf("%v", err)
	}
}
