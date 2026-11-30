package model

import "errors"

var (
	ErrCustomerNameEmpty   = errors.New("customer name cannot be empty")
	ErrCustomerNotFound    = errors.New("customer not found")
	ErrCustomerArchived    = errors.New("cannot update archived customer")
	ErrMeasurementNotFound = errors.New("Customer not found.")
	ErrMeasurementArchived = errors.New("Restore the archived customer before adding measurements.")
)

// ValidationError is a request validation failure; Message is returned to the client.
type ValidationError struct{ Message string }

func (e *ValidationError) Error() string { return e.Message }
