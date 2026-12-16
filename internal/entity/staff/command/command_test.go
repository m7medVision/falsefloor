package command

import (
	"testing"

	entity "github.com/m7medvision/falsefloor/internal/entity/staff"
)

func TestNewRejectsEmptyName(t *testing.T) {
	_, err := New("  ", "Clerk", "Front desk")
	if err != entity.ErrNameRequired {
		t.Fatalf("got %v", err)
	}
}

func TestConfirmFromProbation(t *testing.T) {
	person, err := New("Ada North", "Clerk", "Front desk")
	if err != nil {
		t.Fatal(err)
	}
	person, err = person.Confirm()
	if err != nil {
		t.Fatal(err)
	}
	if person.Status != entity.Active {
		t.Fatalf("status %s", person.Status)
	}
}

func TestConfirmFromActive(t *testing.T) {
	person, err := New("Ben West", "Keeper", "Store room")
	if err != nil {
		t.Fatal(err)
	}
	person, err = person.Confirm()
	if err != nil {
		t.Fatal(err)
	}
	_, err = person.Confirm()
	if err != entity.ErrConfirm {
		t.Fatalf("got %v", err)
	}
}

func TestMarkLeftFromProbation(t *testing.T) {
	person, err := New("Ada North", "Clerk", "Front desk")
	if err != nil {
		t.Fatal(err)
	}
	_, err = person.MarkLeft()
	if err != entity.ErrLeave {
		t.Fatalf("got %v", err)
	}
}

func TestEditWhenLeft(t *testing.T) {
	person, err := New("Cy East", "Auditor", "Year end")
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
	_, err = person.Edit("Changed", "Changed")
	if err != entity.ErrClosed {
		t.Fatalf("got %v", err)
	}
	if person.Role != "Auditor" {
		t.Fatalf("role %s", person.Role)
	}
}

func TestEditKeepsNameStatusAndVersion(t *testing.T) {
	person, err := New("Ada North", "Clerk", "Front desk")
	if err != nil {
		t.Fatal(err)
	}
	person.Version = 4
	next, err := person.Edit("Guide", "Lobby")
	if err != nil {
		t.Fatal(err)
	}
	if next.Name != "Ada North" || next.Status != entity.Probation || next.Version != 4 {
		t.Fatalf("%+v", next)
	}
	if person.Role != "Clerk" {
		t.Fatalf("original role %s", person.Role)
	}
}
