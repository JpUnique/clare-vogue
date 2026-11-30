package model

import "errors"

type ErrorKind int

const (
	KindBadRequest ErrorKind = iota + 1
	KindNotFound
	KindConflict
	KindUnavailable
)

// Error is a business error carrying the kind of failure and its message.
type Error struct {
	Kind    ErrorKind
	Message string
}

func (e *Error) Error() string { return e.Message }

func BadRequest(m string) error  { return &Error{KindBadRequest, m} }
func NotFound(m string) error    { return &Error{KindNotFound, m} }
func Conflict(m string) error    { return &Error{KindConflict, m} }
func Unavailable(m string) error { return &Error{KindUnavailable, m} }

// Storage sentinel errors returned by object storage implementations.
var (
	ErrStorageNotConfigured = errors.New("private media storage is not configured")
	ErrStorageNotFound      = errors.New("object not found")
)
