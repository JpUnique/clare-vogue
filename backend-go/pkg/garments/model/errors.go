package model

import (
	"errors"
	"net/http"
	"strings"
)

// AppError is an expected, client-facing failure.
type AppError struct {
	Status   int
	Messages []string
}

func (e *AppError) Error() string { return strings.Join(e.Messages, "; ") }

func BadRequest(msg string) error { return &AppError{http.StatusBadRequest, []string{msg}} }
func NotFound(msg string) error   { return &AppError{http.StatusNotFound, []string{msg}} }
func Conflict(msg string) error   { return &AppError{http.StatusConflict, []string{msg}} }
func Invalid(msgs []string) error { return &AppError{http.StatusBadRequest, msgs} }
func Forbidden(msg string) error  { return &AppError{http.StatusForbidden, []string{msg}} }

// Sentinel errors for business authorization inside a garment transaction.
var (
	ErrBusinessForbidden = errors.New("business access is not authorized")
	ErrBusinessAmbiguous = errors.New("more than one active owner business is configured for this account")
)
