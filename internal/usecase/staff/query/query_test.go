package query_test

import (
	"context"
	"errors"
	"testing"

	staffentity "github.com/m7medvision/falsefloor/internal/entity/staff"
	"github.com/m7medvision/falsefloor/internal/usecase/staff/query"
)

type fake struct {
	person   staffentity.Staff
	people   []staffentity.Staff
	gotQuery string
	err      error
}

func (f *fake) Get(context.Context, staffentity.ID) (staffentity.Staff, error) {
	return f.person, f.err
}

func (f *fake) List(_ context.Context, text string) ([]staffentity.Staff, error) {
	f.gotQuery = text

	return f.people, f.err
}

func TestGetAndListPassThrough(t *testing.T) {
	t.Parallel()

	person := staffentity.Staff{ID: 1, Name: "Ada North"}
	store := &fake{person: person, people: []staffentity.Staff{person}}

	got, err := (query.GetStaffHandler{Staff: store}).Handle(t.Context(), query.GetStaff{ID: 1})
	if err != nil {
		t.Fatal(err)
	}

	if got.Name != "Ada North" {
		t.Fatalf("name %s", got.Name)
	}

	people, err := (query.ListStaffHandler{Staff: store}).Handle(t.Context(), query.ListStaff{Text: "Ada"})
	if err != nil {
		t.Fatal(err)
	}

	if len(people) != 1 || people[0].Name != "Ada North" {
		t.Fatalf("%+v", people)
	}

	if store.gotQuery != "Ada" {
		t.Fatalf("query %s", store.gotQuery)
	}
}

func TestGetAndListPropagateError(t *testing.T) {
	t.Parallel()

	store := &fake{err: errors.New("down")}

	if _, err := (query.GetStaffHandler{Staff: store}).Handle(t.Context(), query.GetStaff{ID: 1}); err == nil {
		t.Fatal("expected error")
	}

	if _, err := (query.ListStaffHandler{Staff: store}).Handle(t.Context(), query.ListStaff{}); err == nil {
		t.Fatal("expected error")
	}
}
