package honeypot

import (
	"context"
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

type fakeDecoy struct {
	calls   int
	input   string
	records []entityhoneypot.Record
	err     error
}

func (f *fakeDecoy) Lookup(ctx context.Context, input string) ([]entityhoneypot.Record, error) {
	f.calls++
	f.input = input
	return f.records, f.err
}

type fakeWriter struct {
	items []entitysighting.Sighting
}

func (f *fakeWriter) Record(item entitysighting.Sighting) error {
	f.items = append(f.items, item)
	return nil
}

func TestLookupRecordsEachMatchAndRunsDecoy(t *testing.T) {
	writer := &fakeWriter{}
	decoy := &fakeDecoy{records: []entityhoneypot.Record{{ID: 1, Name: "Ada Bait"}}}
	guard := Guard{
		Detector: fakeDetector{matches: []entityhoneypot.Match{
			{RuleID: 942100, Message: "libinjection"},
			{RuleID: 942160, Message: "sleep"},
		}},
		Decoy:     decoy,
		Sightings: writer,
	}
	result, err := guard.Lookup(context.Background(), "' OR 1=1 --")
	if err != nil {
		t.Fatal(err)
	}
	if !result.Triggered || len(result.Records) != 1 || result.Records[0].Name != "Ada Bait" {
		t.Fatalf("%+v", result)
	}
	if decoy.calls != 1 || decoy.input != "' OR 1=1 --" {
		t.Fatalf("%+v", decoy)
	}
	if len(writer.items) != 2 || writer.items[0].RuleID != 942100 || writer.items[1].RuleID != 942160 {
		t.Fatalf("%+v", writer.items)
	}
}

func TestLookupCleanInputSkipsDecoy(t *testing.T) {
	writer := &fakeWriter{}
	decoy := &fakeDecoy{}
	guard := Guard{Detector: fakeDetector{}, Decoy: decoy, Sightings: writer}
	result, err := guard.Lookup(context.Background(), "Ada")
	if err != nil {
		t.Fatal(err)
	}
	if result.Triggered || len(result.Records) != 0 || decoy.calls != 0 || len(writer.items) != 0 {
		t.Fatalf("%+v %+v %+v", result, decoy, writer.items)
	}
}

func TestLookupReturnsDetectorError(t *testing.T) {
	failure := errors.New("detect")
	guard := Guard{Detector: fakeDetector{err: failure}, Decoy: &fakeDecoy{}, Sightings: &fakeWriter{}}
	result, err := guard.Lookup(context.Background(), "Ada")
	if !errors.Is(err, failure) || result.Triggered {
		t.Fatalf("%v %v", result, err)
	}
}

func TestLookupReturnsDecoyError(t *testing.T) {
	failure := errors.New("decoy")
	guard := Guard{
		Detector:  fakeDetector{matches: []entityhoneypot.Match{{RuleID: 942100}}},
		Decoy:     &fakeDecoy{err: failure},
		Sightings: &fakeWriter{},
	}
	result, err := guard.Lookup(context.Background(), "' OR 1=1 --")
	if !errors.Is(err, failure) || result.Triggered {
		t.Fatalf("%v %v", result, err)
	}
}
