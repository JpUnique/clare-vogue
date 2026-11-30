package model

import "net/http"

// Error is a business error carrying the HTTP status and code the API exposes.
type Error struct {
	Status  int
	Code    string
	Message string
}

func (e *Error) Error() string { return e.Message }

func BadRequest(msg string) *Error { return &Error{http.StatusBadRequest, "BAD_REQUEST", msg} }
func NotFound(msg string) *Error   { return &Error{http.StatusNotFound, "NOT_FOUND", msg} }
func Conflict(msg string) *Error   { return &Error{http.StatusConflict, "CONFLICT", msg} }
