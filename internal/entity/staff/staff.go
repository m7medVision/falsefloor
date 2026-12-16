package staff

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/m7medvision/falsefloor/internal/entity"
)

const (
	MaxNameLen = 80
	MaxRoleLen = 80
	MaxNoteLen = 500
)

type ID int64

type Status string

const (
	Probation Status = "probation"
	Active    Status = "active"
	Left      Status = "left"
)

var (
	ErrNameRequired = entity.NewError(entity.KindInvalid, "Name is required.")
	ErrRoleRequired = entity.NewError(entity.KindInvalid, "Role is required.")
	ErrNameTooLong  = entity.NewError(entity.KindInvalid, "Name is too long.")
	ErrRoleTooLong  = entity.NewError(entity.KindInvalid, "Role is too long.")
	ErrNoteTooLong  = entity.NewError(entity.KindInvalid, "Note is too long.")
	ErrClosed       = entity.NewError(entity.KindInvalid, "This person has left. The record is closed.")
	ErrConfirm      = entity.NewError(entity.KindInvalid, "Confirm is only for someone on probation.")
	ErrLeave        = entity.NewError(entity.KindInvalid, "Only an active person can be marked left.")
	ErrConflict     = entity.NewError(entity.KindConflict, "This record changed. Reload it.")
	ErrNotFound     = entity.NewError(entity.KindNotFound, "No such person.")
)

type Staff struct {
	ID        ID        `json:"id" example:"1"`
	Name      string    `json:"name" example:"Ada North"`
	Role      string    `json:"role" example:"Clerk"`
	Note      string    `json:"note" example:"Front desk"`
	Status    Status    `json:"status" enum:"probation,active,left" example:"probation"`
	Version   int64     `json:"version" example:"1"`
	CreatedAt time.Time `json:"created_at" example:"2026-01-01T00:00:00Z"`
	UpdatedAt time.Time `json:"updated_at" example:"2026-01-01T00:00:00Z"`
}

func New(name, role, note string) (Staff, error) {
	name = strings.TrimSpace(name)
	role = strings.TrimSpace(role)

	switch {
	case name == "":
		return Staff{}, ErrNameRequired
	case role == "":
		return Staff{}, ErrRoleRequired
	case utf8.RuneCountInString(name) > MaxNameLen:
		return Staff{}, ErrNameTooLong
	case utf8.RuneCountInString(role) > MaxRoleLen:
		return Staff{}, ErrRoleTooLong
	case utf8.RuneCountInString(note) > MaxNoteLen:
		return Staff{}, ErrNoteTooLong
	}

	return Staff{Name: name, Role: role, Note: note, Status: Probation}, nil
}

func (s Staff) Edit(role, note string) (Staff, error) {
	if s.Status == Left {
		return Staff{}, ErrClosed
	}

	role = strings.TrimSpace(role)

	switch {
	case role == "":
		return Staff{}, ErrRoleRequired
	case utf8.RuneCountInString(role) > MaxRoleLen:
		return Staff{}, ErrRoleTooLong
	case utf8.RuneCountInString(note) > MaxNoteLen:
		return Staff{}, ErrNoteTooLong
	}

	s.Role = role
	s.Note = note

	return s, nil
}

func (s Staff) Confirm() (Staff, error) {
	if s.Status != Probation {
		return Staff{}, ErrConfirm
	}

	s.Status = Active

	return s, nil
}

func (s Staff) MarkLeft() (Staff, error) {
	if s.Status != Active {
		return Staff{}, ErrLeave
	}

	s.Status = Left

	return s, nil
}
