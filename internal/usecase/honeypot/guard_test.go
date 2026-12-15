package honeypot

import (
	"errors"
	"testing"

	entityhoneypot "honeypot_golang/internal/entity/honeypot"
	entitysighting "honeypot_golang/internal/entity/sighting"
)

type fakeDetector struct {
	matches []entityhoneypot.Match
	err     error
}

func (f fakeDetector) Detect(string) ([]entityhoneypot.Match, error) {
	return f.matches, f.err
}

type fakeWriter struct {
	items []entitysighting.Sighting
}

func (f *fakeWriter) Record(item entitysighting.Sighting) error {
	f.items = append(f.items, item)
	return nil
}

func TestCheckRecordsEachMatch(t *testing.T) {
	writer := &fakeWriter{}
	guard := Guard{
		Detector: fakeDetector{matches: []entityhoneypot.Match{
			{RuleID: 942100, Message: "libinjection"},
			{RuleID: 942160, Message: "sleep"},
		}},
		Sightings: writer,
	}
	triggered, err := guard.Check("' OR 1=1 --")
	if err != nil {
		t.Fatal(err)
	}
	if !triggered {
		t.Fatal("not triggered")
	}
	if len(writer.items) != 2 || writer.items[0].RuleID != 942100 || writer.items[1].RuleID != 942160 {
		t.Fatalf("%+v", writer.items)
	}
}

func TestCheckCleanInputWritesNothing(t *testing.T) {
	writer := &fakeWriter{}
	guard := Guard{Detector: fakeDetector{}, Sightings: writer}
	triggered, err := guard.Check("Ada")
	if err != nil {
		t.Fatal(err)
	}
	if triggered || len(writer.items) != 0 {
		t.Fatalf("%v %+v", triggered, writer.items)
	}
}

func TestCheckReturnsDetectorError(t *testing.T) {
	failure := errors.New("detect")
	guard := Guard{Detector: fakeDetector{err: failure}, Sightings: &fakeWriter{}}
	triggered, err := guard.Check("Ada")
	if !errors.Is(err, failure) || triggered {
		t.Fatalf("%v %v", triggered, err)
	}
}
