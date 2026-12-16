package command_test

import (
	"context"
	"errors"
	"testing"

	staffentity "github.com/m7medvision/falsefloor/internal/entity/staff"
	"github.com/m7medvision/falsefloor/internal/usecase/staff/command"
)

type fake struct {
	people  map[staffentity.ID]staffentity.Staff
	created int
	saved   int
}

func (f *fake) Create(_ context.Context, person staffentity.Staff) (staffentity.Staff, error) {
	f.created++
	person.ID = 1
	person.Version = 1
	f.people[person.ID] = person

	return person, nil
}

func (f *fake) Save(_ context.Context, person staffentity.Staff, loadedVersion int64) (staffentity.Staff, error) {
	f.saved++
	person.Version = loadedVersion + 1
	f.people[person.ID] = person

	return person, nil
}

func (f *fake) Load(_ context.Context, id staffentity.ID) (staffentity.Staff, error) {
	person, ok := f.people[id]
	if !ok {
		return staffentity.Staff{}, staffentity.ErrNotFound
	}

	return person, nil
}

func TestCreateRejectsEmptyName(t *testing.T) {
	t.Parallel()

	store := &fake{people: map[staffentity.ID]staffentity.Staff{}}

	_, err := (command.CreateStaffHandler{Staff: store}).Handle(t.Context(), command.CreateStaff{
		Name: "  ",
		Role: "Clerk",
		Note: "Front desk",
	})
	if !errors.Is(err, staffentity.ErrNameRequired) {
		t.Fatalf("got %v", err)
	}

	if store.created != 0 {
		t.Fatalf("created %d", store.created)
	}
}

func TestConfirmFromProbationSaves(t *testing.T) {
	t.Parallel()

	person, err := staffentity.New("Ada North", "Clerk", "Front desk")
	if err != nil {
		t.Fatal(err)
	}

	person.ID = 1
	person.Version = 1

	store := &fake{people: map[staffentity.ID]staffentity.Staff{1: person}}

	got, err := (command.ConfirmStaffHandler{Staff: store}).Handle(t.Context(), command.ConfirmStaff{ID: 1, Version: 1})
	if err != nil {
		t.Fatal(err)
	}

	if got.Status != staffentity.Active || store.saved != 1 {
		t.Fatalf("%+v saved %d", got, store.saved)
	}
}

func TestConfirmFromActiveDoesNotSave(t *testing.T) {
	t.Parallel()

	person, err := staffentity.New("Ben West", "Keeper", "Store room")
	if err != nil {
		t.Fatal(err)
	}

	person, err = person.Confirm()
	if err != nil {
		t.Fatal(err)
	}

	person.ID = 2
	person.Version = 1

	store := &fake{people: map[staffentity.ID]staffentity.Staff{2: person}}

	_, err = (command.ConfirmStaffHandler{Staff: store}).Handle(t.Context(), command.ConfirmStaff{ID: 2, Version: 1})
	if !errors.Is(err, staffentity.ErrConfirm) {
		t.Fatalf("got %v", err)
	}

	if store.saved != 0 || store.people[2].Status != staffentity.Active {
		t.Fatalf("saved %d status %s", store.saved, store.people[2].Status)
	}
}

func TestLeaveFromProbationDoesNotSave(t *testing.T) {
	t.Parallel()

	person, err := staffentity.New("Ada North", "Clerk", "Front desk")
	if err != nil {
		t.Fatal(err)
	}

	person.ID = 1
	person.Version = 1

	store := &fake{people: map[staffentity.ID]staffentity.Staff{1: person}}

	_, err = (command.LeaveStaffHandler{Staff: store}).Handle(t.Context(), command.LeaveStaff{ID: 1, Version: 1})
	if !errors.Is(err, staffentity.ErrLeave) {
		t.Fatalf("got %v", err)
	}

	if store.saved != 0 {
		t.Fatalf("saved %d", store.saved)
	}
}

func TestEditWhenLeftDoesNotSave(t *testing.T) {
	t.Parallel()

	person, err := staffentity.New("Cy East", "Auditor", "Year end")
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

	store := &fake{people: map[staffentity.ID]staffentity.Staff{3: person}}

	_, err = (command.EditStaffHandler{Staff: store}).Handle(t.Context(), command.EditStaff{
		ID:      3,
		Role:    "Changed",
		Note:    "Changed",
		Version: 1,
	})
	if !errors.Is(err, staffentity.ErrClosed) {
		t.Fatalf("got %v", err)
	}

	if store.saved != 0 || store.people[3].Role != "Auditor" {
		t.Fatalf("saved %d role %s", store.saved, store.people[3].Role)
	}
}

func TestEditStaleVersionDoesNotSave(t *testing.T) {
	t.Parallel()

	person, err := staffentity.New("Ada North", "Clerk", "Front desk")
	if err != nil {
		t.Fatal(err)
	}

	person.ID = 1
	person.Version = 2

	store := &fake{people: map[staffentity.ID]staffentity.Staff{1: person}}

	_, err = (command.EditStaffHandler{Staff: store}).Handle(t.Context(), command.EditStaff{
		ID:      1,
		Role:    "Guide",
		Note:    "Lobby",
		Version: 1,
	})
	if !errors.Is(err, staffentity.ErrConflict) {
		t.Fatalf("got %v", err)
	}

	if store.saved != 0 {
		t.Fatalf("saved %d", store.saved)
	}
}
