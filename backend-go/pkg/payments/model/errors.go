package model

import "errors"

type ErrorKind int

const (
	KindBadRequest ErrorKind = iota + 1
	KindNotFound
	KindConflict
)

// Error is a business error carrying the kind of failure and its message.
type Error struct {
	Kind    ErrorKind
	Message string
}

func (e *Error) Error() string { return e.Message }

func BadRequest(msg string) error { return &Error{KindBadRequest, msg} }
func Conflict(msg string) error   { return &Error{KindConflict, msg} }
func NotFound(msg string) error   { return &Error{KindNotFound, msg} }

// Sentinel errors for business authorization inside a payment transaction.
var (
	ErrBusinessForbidden = errors.New("Business access is not authorized.")
	ErrBusinessAmbiguous = errors.New("More than one active owner business is configured for this account.")
)
