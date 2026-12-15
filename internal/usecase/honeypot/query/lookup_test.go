package query

import (
	"context"
	"errors"
	"testing"

	entityhoneypot "honeypot_golang/internal/entity/honeypot"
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

func TestLookupDetectsAndReadsDecoy(t *testing.T) {
	matches := []entityhoneypot.Match{
		{RuleID: 942100, Message: "libinjection"},
		{RuleID: 942160, Message: "sleep"},
	}
	decoy := &fakeDecoy{records: []entityhoneypot.Record{{ID: 1, Name: "Ada Bait"}}}
	queries := Queries{Detector: fakeDetector{matches: matches}, Decoy: decoy}
	result, err := queries.Lookup(context.Background(), "' OR 1=1 --")
	if err != nil {
		t.Fatal(err)
	}
	if !result.Triggered || len(result.Matches) != 2 || len(result.Records) != 1 || result.Records[0].Name != "Ada Bait" {
		t.Fatalf("%+v", result)
	}
	if decoy.calls != 1 || decoy.input != "' OR 1=1 --" {
		t.Fatalf("%+v", decoy)
	}
}

func TestLookupCleanInputSkipsDecoy(t *testing.T) {
	decoy := &fakeDecoy{}
	queries := Queries{Detector: fakeDetector{}, Decoy: decoy}
	result, err := queries.Lookup(context.Background(), "Ada")
	if err != nil {
		t.Fatal(err)
	}
	if result.Triggered || len(result.Records) != 0 || decoy.calls != 0 {
		t.Fatalf("%+v %+v", result, decoy)
	}
}

func TestLookupReturnsDetectorError(t *testing.T) {
	failure := errors.New("detect")
	queries := Queries{Detector: fakeDetector{err: failure}, Decoy: &fakeDecoy{}}
	result, err := queries.Lookup(context.Background(), "Ada")
	if !errors.Is(err, failure) || result.Triggered {
		t.Fatalf("%v %v", result, err)
	}
}

func TestLookupReturnsDecoyError(t *testing.T) {
	failure := errors.New("decoy")
	queries := Queries{
		Detector: fakeDetector{matches: []entityhoneypot.Match{{RuleID: 942100}}},
		Decoy:    &fakeDecoy{err: failure},
	}
	result, err := queries.Lookup(context.Background(), "' OR 1=1 --")
	if !errors.Is(err, failure) || result.Triggered {
		t.Fatalf("%v %v", result, err)
	}
}
