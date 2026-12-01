package repository

import (
	"context"

	"github.com/jpunique/clare-vogue/backend/pkg/customers/model"
)

// Repository is the persistence contract for customers, their events and measurements.
type Repository interface {
	CreateCustomer(ctx context.Context, businessID, name string, phone, email, preferredContact, internalNotes *string) (*model.Customer, error)
	ListCustomers(ctx context.Context, businessID string, search *string, includeArchived bool, limit, offset int) ([]*model.Customer, error)
	GetCustomer(ctx context.Context, customerID, businessID string) (*model.Customer, error)
	UpdateCustomer(ctx context.Context, customerID, businessID string, name, phone, email, preferredContact, internalNotes *string) (*model.Customer, error)
	ArchiveCustomer(ctx context.Context, customerID, businessID string) error
	RestoreCustomer(ctx context.Context, customerID, businessID string) error
	CreateCustomerEvent(ctx context.Context, businessID, customerID, actorID, eventType, metadata string) (string, error)

	GetCustomerArchiveState(ctx context.Context, businessID, customerID string) (exists bool, archived bool, err error)
	CreateMeasurementSet(ctx context.Context, in model.NewMeasurementSet) (*model.MeasurementSet, error)
	ListMeasurementSets(ctx context.Context, businessID, customerID string) ([]*model.MeasurementSet, error)
}
