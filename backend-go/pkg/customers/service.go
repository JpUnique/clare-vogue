package customers

import (
	"context"
	"fmt"
	"strings"

	"github.com/jpunique/clare-vogue/backend/pkg/database"
)

type Service struct {
	db *database.DB
}

func NewService(db *database.DB) *Service {
	return &Service{db: db}
}

type CustomerResponse struct {
	ID               string  `json:"id"`
	Name             string  `json:"name"`
	Phone            *string `json:"phone,omitempty"`
	Email            *string `json:"email,omitempty"`
	ArchivedAt       *string `json:"archivedAt,omitempty"`
	CreatedAt        string  `json:"createdAt"`
	UpdatedAt        string  `json:"updatedAt"`
	PreferredContact *string `json:"preferredContact,omitempty"`
	InternalNotes    *string `json:"internalNotes,omitempty"`
}

func (s *Service) CreateCustomer(ctx context.Context, businessID string, name string, phone, email, preferredContact, internalNotes *string) (*CustomerResponse, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, fmt.Errorf("customer name cannot be empty")
	}

	// Normalize email
	if email != nil {
		e := strings.TrimSpace(strings.ToLower(*email))
		email = &e
	}

	// Normalize phone
	if phone != nil {
		p := strings.TrimSpace(*phone)
		phone = &p
	}

	// Normalize notes
	if internalNotes != nil {
		n := strings.TrimSpace(*internalNotes)
		internalNotes = &n
	}

	cust, err := s.db.CreateCustomer(ctx, businessID, name, phone, email, preferredContact, internalNotes)
	if err != nil {
		return nil, err
	}

	return &CustomerResponse{
		ID:               cust.ID,
		Name:             cust.Name,
		Phone:            cust.Phone,
		Email:            cust.Email,
		ArchivedAt:       cust.ArchivedAt,
		CreatedAt:        cust.CreatedAt,
		UpdatedAt:        cust.UpdatedAt,
		PreferredContact: cust.PreferredContact,
		InternalNotes:    cust.InternalNotes,
	}, nil
}

func (s *Service) ListCustomers(ctx context.Context, businessID string, search *string, includeArchived bool, limit int, offset int) ([]*CustomerResponse, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}

	customers, err := s.db.ListCustomers(ctx, businessID, search, includeArchived, limit, offset)
	if err != nil {
		return nil, err
	}

	var responses []*CustomerResponse
	for _, cust := range customers {
		responses = append(responses, &CustomerResponse{
			ID:               cust.ID,
			Name:             cust.Name,
			Phone:            cust.Phone,
			Email:            cust.Email,
			ArchivedAt:       cust.ArchivedAt,
			CreatedAt:        cust.CreatedAt,
			UpdatedAt:        cust.UpdatedAt,
			PreferredContact: cust.PreferredContact,
			InternalNotes:    cust.InternalNotes,
		})
	}

	return responses, nil
}

func (s *Service) GetCustomer(ctx context.Context, customerID, businessID string) (*CustomerResponse, error) {
	cust, err := s.db.GetCustomer(ctx, customerID, businessID)
	if err != nil {
		return nil, err
	}
	if cust == nil {
		return nil, fmt.Errorf("customer not found")
	}

	return &CustomerResponse{
		ID:               cust.ID,
		Name:             cust.Name,
		Phone:            cust.Phone,
		Email:            cust.Email,
		ArchivedAt:       cust.ArchivedAt,
		CreatedAt:        cust.CreatedAt,
		UpdatedAt:        cust.UpdatedAt,
		PreferredContact: cust.PreferredContact,
		InternalNotes:    cust.InternalNotes,
	}, nil
}

func (s *Service) UpdateCustomer(ctx context.Context, customerID, businessID string, name, phone, email, preferredContact, internalNotes *string) (*CustomerResponse, error) {
	// Validate current state
	current, err := s.db.GetCustomer(ctx, customerID, businessID)
	if err != nil || current == nil {
		return nil, fmt.Errorf("customer not found")
	}

	if current.ArchivedAt != nil {
		return nil, fmt.Errorf("cannot update archived customer")
	}

	// Normalize inputs
	if name != nil {
		n := strings.TrimSpace(*name)
		if n == "" {
			return nil, fmt.Errorf("customer name cannot be empty")
		}
		name = &n
	}

	if email != nil {
		e := strings.TrimSpace(strings.ToLower(*email))
		email = &e
	}

	if phone != nil {
		p := strings.TrimSpace(*phone)
		phone = &p
	}

	if internalNotes != nil {
		n := strings.TrimSpace(*internalNotes)
		internalNotes = &n
	}

	cust, err := s.db.UpdateCustomer(ctx, customerID, businessID, name, phone, email, preferredContact, internalNotes)
	if err != nil {
		return nil, err
	}

	return &CustomerResponse{
		ID:               cust.ID,
		Name:             cust.Name,
		Phone:            cust.Phone,
		Email:            cust.Email,
		ArchivedAt:       cust.ArchivedAt,
		CreatedAt:        cust.CreatedAt,
		UpdatedAt:        cust.UpdatedAt,
		PreferredContact: cust.PreferredContact,
		InternalNotes:    cust.InternalNotes,
	}, nil
}

func (s *Service) ArchiveCustomer(ctx context.Context, customerID, businessID string) error {
	return s.db.ArchiveCustomer(ctx, customerID, businessID)
}

func (s *Service) RestoreCustomer(ctx context.Context, customerID, businessID string) error {
	return s.db.RestoreCustomer(ctx, customerID, businessID)
}
