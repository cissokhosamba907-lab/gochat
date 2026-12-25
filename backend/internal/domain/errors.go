package domain

import "errors"

var (
	ErrNotFound     = errors.New("not found")
	ErrConflict     = errors.New("conflict")
	ErrInvalidInput = errors.New("invalid input")
	ErrUnauthorized = errors.New("unauthorized")
)

type Error struct {
	kind    error
	message string
}

func (e *Error) Error() string {
	if e.message != "" {
		return e.message
	}
	return e.kind.Error()
}

func (e *Error) Unwrap() error {
	return e.kind
}

func NotFound(message string) error {
	return &Error{kind: ErrNotFound, message: message}
}

func Conflict(message string) error {
	return &Error{kind: ErrConflict, message: message}
}

func InvalidInput(message string) error {
	return &Error{kind: ErrInvalidInput, message: message}
}

func Unauthorized(message string) error {
	return &Error{kind: ErrUnauthorized, message: message}
}
