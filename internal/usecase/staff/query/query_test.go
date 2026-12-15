package query

import (
	"context"
	"testing"

	entity "github.com/m7medvision/falsefloor/internal/entity/staff"
)

type fake struct {
	person entity.Staff
	people []entity.Staff
}

func (f fake) Create(context.Context, entity.Staff) (entity.Staff, error) {
	return entity.Staff{}, nil
}

func (f fake) Save(context.Context, entity.Staff, int64) (entity.Staff, error) {
	return entity.Staff{}, nil
}

func (f fake) Get(context.Context, entity.ID) (entity.Staff, error) {
	return f.person, nil
}

func (f fake) List(context.Context, string) ([]entity.Staff, error) {
	return f.people, nil
}

func (f fake) Empty(context.Context) (bool, error) {
	return false, nil
}

func TestGetAndListPassThrough(t *testing.T) {
	person := entity.Staff{ID: 1, Name: "Ada North"}
	store := fake{person: person, people: []entity.Staff{person}}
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
