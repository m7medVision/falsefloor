package command

import (
	"strings"
	"time"
	"unicode/utf8"

	entity "github.com/m7medvision/falsefloor/internal/entity/staff"
)

const (
	maxName = 80
	maxRole = 80
	maxNote = 500
)

type Staff struct {
	ID        entity.ID
	Name      string
	Role      string
	Note      string
	Status    entity.Status
	Version   int64
	CreatedAt time.Time
	UpdatedAt time.Time
}

func New(name, role, note string) (Staff, error) {
	name = strings.TrimSpace(name)
	role = strings.TrimSpace(role)
	if name == "" {
		return Staff{}, entity.ErrNameRequired
	}
	if role == "" {
		return Staff{}, entity.ErrRoleRequired
	}
	if utf8.RuneCountInString(name) > maxName {
		return Staff{}, entity.ErrNameTooLong
	}
	if utf8.RuneCountInString(role) > maxRole {
		return Staff{}, entity.ErrRoleTooLong
	}
	if utf8.RuneCountInString(note) > maxNote {
		return Staff{}, entity.ErrNoteTooLong
	}
	return Staff{Name: name, Role: role, Note: note, Status: entity.Probation}, nil
}

func (s Staff) Edit(role, note string) (Staff, error) {
	if s.Status == entity.Left {
		return Staff{}, entity.ErrClosed
	}
	role = strings.TrimSpace(role)
	if role == "" {
		return Staff{}, entity.ErrRoleRequired
	}
	if utf8.RuneCountInString(role) > maxRole {
		return Staff{}, entity.ErrRoleTooLong
	}
	if utf8.RuneCountInString(note) > maxNote {
		return Staff{}, entity.ErrNoteTooLong
	}
	s.Role = role
	s.Note = note
	return s, nil
}

func (s Staff) Confirm() (Staff, error) {
	if s.Status != entity.Probation {
		return Staff{}, entity.ErrConfirm
	}
	s.Status = entity.Active
	return s, nil
}

func (s Staff) MarkLeft() (Staff, error) {
	if s.Status != entity.Active {
		return Staff{}, entity.ErrLeave
	}
	s.Status = entity.Left
	return s, nil
}
