package repository

import (
	"context"

	"github.com/jpunique/clare-vogue/backend/pkg/database"
	"github.com/jpunique/clare-vogue/backend/pkg/workroom/model"
)

type PurchaseItemRepository interface {
	CreatePurchaseItem(ctx context.Context, businessID, userID string, in model.CreatePurchaseItemRequest) (*model.PurchaseItem, error)
	ListPurchaseItems(ctx context.Context, businessID string, limit, offset int) ([]*model.PurchaseItem, error)
	GetPurchaseItem(ctx context.Context, itemID, businessID string) (*model.PurchaseItem, error)
	UpdatePurchaseItem(ctx context.Context, itemID, businessID string, in model.UpdatePurchaseItemRequest) (*model.PurchaseItem, error)
	DeletePurchaseItem(ctx context.Context, itemID, businessID string) error
}

type AppointmentRepository interface {
	ListAppointments(ctx context.Context, businessID string) ([]*model.AppointmentListItem, error)
	CustomerExists(ctx context.Context, businessID, customerID string) (bool, error)
	// GetOrderCustomerID returns the owning customer of an order, or "" when the order does not exist.
	GetOrderCustomerID(ctx context.Context, businessID, orderID string) (string, error)
	GarmentBelongsToOrder(ctx context.Context, businessID, garmentID, orderID, customerID string) (bool, error)
	CreateAppointment(ctx context.Context, in model.NewAppointment) (*model.Appointment, error)
	// UpdateAppointment returns nil when the appointment does not exist.
	UpdateAppointment(ctx context.Context, businessID, appointmentID string, in model.AppointmentUpdate) (*model.Appointment, error)
}

type ClientStoryRepository interface {
	ListClientStories(ctx context.Context, businessID string) ([]*model.ClientStoryListItem, error)
	GetStoryGarment(ctx context.Context, businessID, garmentID string) (*model.StoryGarment, error)
	GetStoryMedia(ctx context.Context, businessID, mediaID string) (*model.StoryMedia, error)
	ClientStoryExistsForMedia(ctx context.Context, businessID, mediaID string) (bool, error)
	// CreateClientStory returns nil when a story already exists for the media.
	CreateClientStory(ctx context.Context, in model.NewClientStory) (*model.ClientStory, error)
}

// Repository is the full persistence contract for the workroom module.
type Repository interface {
	PurchaseItemRepository
	AppointmentRepository
	ClientStoryRepository
}

type postgresRepository struct {
	db *database.DB
}

func New(db *database.DB) Repository {
	return &postgresRepository{db: db}
}
