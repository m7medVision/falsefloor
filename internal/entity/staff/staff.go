package staff

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

type ID int64

type Status string

const (
	Probation Status = "probation"
	Active    Status = "active"
	Left      Status = "left"
)

const (
	maxName = 80
	maxRole = 80
	maxNote = 500
)

var (
	ErrNameRequired = errors.New("Name is required.")
	ErrRoleRequired = errors.New("Role is required.")
	ErrNameTooLong  = errors.New("Name is too long.")
	ErrRoleTooLong  = errors.New("Role is too long.")
	ErrNoteTooLong  = errors.New("Note is too long.")
	ErrClosed       = errors.New("This person has left. The record is closed.")
	ErrConfirm      = errors.New("Confirm is only for someone on probation.")
	ErrLeave        = errors.New("Only an active person can be marked left.")
	ErrConflict     = errors.New("This record changed. Reload it.")
	ErrNotFound     = errors.New("No such person.")
)

type Staff struct {
	ID        ID
	Name      string
	Role      string
	Note      string
	Status    Status
	Version   int64
	CreatedAt time.Time
	UpdatedAt time.Time
}

func New(name, role, note string) (Staff, error) {
	name = strings.TrimSpace(name)
	role = strings.TrimSpace(role)
	if name == "" {
		return Staff{}, ErrNameRequired
	}
	if role == "" {
		return Staff{}, ErrRoleRequired
	}
	if utf8.RuneCountInString(name) > maxName {
		return Staff{}, ErrNameTooLong
	}
	if utf8.RuneCountInString(role) > maxRole {
		return Staff{}, ErrRoleTooLong
	}
	if utf8.RuneCountInString(note) > maxNote {
		return Staff{}, ErrNoteTooLong
	}
	return Staff{Name: name, Role: role, Note: note, Status: Probation}, nil
}

func (s Staff) Edit(role, note string) (Staff, error) {
	if s.Status == Left {
		return Staff{}, ErrClosed
	}
	role = strings.TrimSpace(role)
	if role == "" {
		return Staff{}, ErrRoleRequired
	}
	if utf8.RuneCountInString(role) > maxRole {
		return Staff{}, ErrRoleTooLong
	}
	if utf8.RuneCountInString(note) > maxNote {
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
