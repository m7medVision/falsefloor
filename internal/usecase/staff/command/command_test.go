package command

import (
	"context"
	"testing"

	entity "github.com/m7medvision/falsefloor/internal/entity/staff"
)

type fake struct {
	people  map[entity.ID]entity.Staff
	created int
	saved   int
}

func (f *fake) Create(_ context.Context, person entity.Staff) (entity.Staff, error) {
	f.created++
	person.ID = 1
	person.Version = 1
	f.people[person.ID] = person
	return person, nil
}

func (f *fake) Save(_ context.Context, person entity.Staff, _ int64) (entity.Staff, error) {
	f.saved++
	person.Version++
	f.people[person.ID] = person
	return person, nil
}

func (f *fake) Get(_ context.Context, id entity.ID) (entity.Staff, error) {
	person, ok := f.people[id]
	if !ok {
		return entity.Staff{}, entity.ErrNotFound
	}
	return person, nil
}

func (f *fake) List(context.Context, string) ([]entity.Staff, error) {
	return nil, nil
}

func (f *fake) Empty(context.Context) (bool, error) {
	return len(f.people) == 0, nil
}

func TestCreateRejectsEmptyName(t *testing.T) {
	store := &fake{people: map[entity.ID]entity.Staff{}}
	_, err := (Commands{Repo: store}).Create(context.Background(), "  ", "Clerk", "Front desk")
	if err != entity.ErrNameRequired {
		t.Fatalf("got %v", err)
	}
	if store.created != 0 {
		t.Fatalf("created %d", store.created)
	}
}

func TestConfirmFromProbationSaves(t *testing.T) {
	person, err := entity.New("Ada North", "Clerk", "Front desk")
	if err != nil {
		t.Fatal(err)
	}
	person.ID = 1
	person.Version = 1
	store := &fake{people: map[entity.ID]entity.Staff{1: person}}
	got, err := (Commands{Repo: store}).Confirm(context.Background(), 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != entity.Active || store.saved != 1 {
		t.Fatalf("%+v saved %d", got, store.saved)
	}
}

func TestConfirmFromActiveDoesNotSave(t *testing.T) {
	person, err := entity.New("Ben West", "Keeper", "Store room")
	if err != nil {
		t.Fatal(err)
	}
	person, err = person.Confirm()
	if err != nil {
		t.Fatal(err)
	}
	person.ID = 2
	person.Version = 1
	store := &fake{people: map[entity.ID]entity.Staff{2: person}}
	_, err = (Commands{Repo: store}).Confirm(context.Background(), 2, 1)
	if err != entity.ErrConfirm {
		t.Fatalf("got %v", err)
	}
	if store.saved != 0 || store.people[2].Status != entity.Active {
		t.Fatalf("saved %d status %s", store.saved, store.people[2].Status)
	}
}

func TestLeaveFromProbationDoesNotSave(t *testing.T) {
	person, err := entity.New("Ada North", "Clerk", "Front desk")
	if err != nil {
		t.Fatal(err)
	}
	person.ID = 1
	person.Version = 1
	store := &fake{people: map[entity.ID]entity.Staff{1: person}}
	_, err = (Commands{Repo: store}).Leave(context.Background(), 1, 1)
	if err != entity.ErrLeave {
		t.Fatalf("got %v", err)
	}
	if store.saved != 0 {
		t.Fatalf("saved %d", store.saved)
	}
}

func TestEditWhenLeftDoesNotSave(t *testing.T) {
	person, err := entity.New("Cy East", "Auditor", "Year end")
	if err != nil {
		t.Fatal(err)
	}
	person, err = person.Confirm()
	if err != nil {
		t.Fatal(err)
	}
	person, err = person.MarkLeft()
	if err != nil {
		t.Fatal(err)
	}
	person.ID = 3
	person.Version = 1
	store := &fake{people: map[entity.ID]entity.Staff{3: person}}
	_, err = (Commands{Repo: store}).Edit(context.Background(), 3, "Changed", "Changed", 1)
	if err != entity.ErrClosed {
		t.Fatalf("got %v", err)
	}
	if store.saved != 0 || store.people[3].Role != "Auditor" {
		t.Fatalf("saved %d role %s", store.saved, store.people[3].Role)
	}
}
