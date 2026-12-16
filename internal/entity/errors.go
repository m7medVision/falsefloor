package entity

import (
	"errors"
	"log/slog"
)

type Kind int

const (
	KindInternal Kind = iota
	KindInvalid
	KindUnauthenticated
	KindForbidden
	KindNotFound
	KindExists
	KindConflict
	KindUnavailable
	KindUpstream
	KindNotImplemented
	KindRateLimited
)

type Error struct {
	kind Kind
	msg  string
}

func NewError(kind Kind, msg string) *Error {
	return &Error{kind: kind, msg: msg}
}

func (e *Error) Error() string { return e.msg }

func (e *Error) Kind() Kind { return e.kind }

func KindOf(err error) Kind {
	var e *Error
	if errors.As(err, &e) {
		return e.kind
	}

	return KindInternal
}

func Message(err error) string {
	var e *Error
	if errors.As(err, &e) && e.kind != KindInternal {
		return e.msg
	}

	return "internal server error"
}

func (k Kind) LogLevel() (slog.Level, bool) {
	switch k {
	case KindInvalid, KindUnauthenticated, KindForbidden, KindNotFound, KindExists, KindRateLimited:
		return 0, false
	case KindConflict, KindUnavailable, KindNotImplemented:
		return slog.LevelWarn, true
	case KindInternal, KindUpstream:
	}

	return slog.LevelError, true
}
