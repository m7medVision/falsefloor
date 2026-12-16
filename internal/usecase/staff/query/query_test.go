package query

import (
	"context"
	"testing"

	entity "github.com/m7medvision/falsefloor/internal/entity/staff"
	entityquery "github.com/m7medvision/falsefloor/internal/entity/staff/query"
)

type fake struct {
	person entityquery.Staff
	people []entityquery.Staff
}

func (f fake) Get(context.Context, entity.ID) (entityquery.Staff, error) {
	return f.person, nil
}

func (f fake) List(context.Context, string) ([]entityquery.Staff, error) {
	return f.people, nil
}

func (f fake) Empty(context.Context) (bool, error) {
	return false, nil
}

func TestGetAndListPassThrough(t *testing.T) {
	person := entityquery.Staff{ID: 1, Name: "Ada North"}
	store := fake{person: person, people: []entityquery.Staff{person}}
	queries := Queries{Repo: store}
	got, err := queries.Get(context.Background(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "Ada North" {
		t.Fatalf("name %s", got.Name)
	}
	people, err := queries.List(context.Background(), "Ada")
	if err != nil {
		t.Fatal(err)
	}
	if len(people) != 1 || people[0].Name != "Ada North" {
		t.Fatalf("%+v", people)
	}
}
