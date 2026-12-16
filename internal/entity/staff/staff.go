package staff

import "errors"

type ID int64

type Status string

const (
	Probation Status = "probation"
	Active    Status = "active"
	Left      Status = "left"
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
