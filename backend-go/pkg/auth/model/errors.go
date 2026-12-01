package model

import "errors"

var (
	ErrUsernameInUse            = errors.New("username already in use")
	ErrUsernameTaken            = errors.New("that username is already in use")
	ErrInvalidCredentials       = errors.New("invalid username or password")
	ErrResetDeliveryUnavailable = errors.New("password reset email is not configured")

	// ErrUniqueViolation is returned by repositories when an insert hits a unique constraint.
	ErrUniqueViolation = errors.New("unique constraint violation")
)

// ValidationError is a request validation failure; Message is returned to the client.
type ValidationError struct{ Message string }

func (e *ValidationError) Error() string { return e.Message }
