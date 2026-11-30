package service

import (
	"context"
	"strings"

	"github.com/jpunique/clare-vogue/backend/pkg/customers/model"
	"github.com/jpunique/clare-vogue/backend/pkg/customers/repository"
)

type Service struct {
	repo repository.Repository
}

func New(repo repository.Repository) *Service {
	return &Service{repo: repo}
}

func toResponse(c *model.Customer) *model.CustomerResponse {
	return &model.CustomerResponse{
		ID:               c.ID,
		Name:             c.Name,
		Phone:            c.Phone,
		Email:            c.Email,
		ArchivedAt:       c.ArchivedAt,
		CreatedAt:        c.CreatedAt,
		UpdatedAt:        c.UpdatedAt,
		PreferredContact: c.PreferredContact,
		InternalNotes:    c.InternalNotes,
	}
}

func trimmed(v *string) *string {
	if v == nil {
		return nil
	}
	t := strings.TrimSpace(*v)
	return &t
}

func normalizedEmail(v *string) *string {
	if v == nil {
		return nil
	}
	e := strings.TrimSpace(strings.ToLower(*v))
	return &e
}

// recordEvent writes an audit event when an actor is known; failures are ignored.
func (s *Service) recordEvent(ctx context.Context, businessID, customerID, userID, eventType string) {
	if userID != "" {
		_, _ = s.repo.CreateCustomerEvent(ctx, businessID, customerID, userID, eventType, "{}")
	}
}

func (s *Service) CreateCustomer(ctx context.Context, businessID, userID string, req *model.CreateRequest) (*model.CustomerResponse, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, model.ErrCustomerNameEmpty
	}

	cust, err := s.repo.CreateCustomer(ctx, businessID, name, trimmed(req.Phone), normalizedEmail(req.Email), req.PreferredContact, trimmed(req.InternalNotes))
	if err != nil {
		return nil, err
	}

	s.recordEvent(ctx, businessID, cust.ID, userID, "created")
	return toResponse(cust), nil
}

func (s *Service) ListCustomers(ctx context.Context, businessID string, search *string, includeArchived bool, limit, offset int) ([]*model.CustomerResponse, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}

	customers, err := s.repo.ListCustomers(ctx, businessID, search, includeArchived, limit, offset)
	if err != nil {
		return nil, err
	}

	var responses []*model.CustomerResponse
	for _, cust := range customers {
		responses = append(responses, toResponse(cust))
	}
	return responses, nil
}

func (s *Service) GetCustomer(ctx context.Context, customerID, businessID string) (*model.CustomerResponse, error) {
	cust, err := s.repo.GetCustomer(ctx, customerID, businessID)
	if err != nil {
		return nil, err
	}
	if cust == nil {
		return nil, model.ErrCustomerNotFound
	}
	return toResponse(cust), nil
}

func (s *Service) UpdateCustomer(ctx context.Context, customerID, businessID, userID string, req *model.UpdateRequest) (*model.CustomerResponse, error) {
	current, err := s.repo.GetCustomer(ctx, customerID, businessID)
	if err != nil || current == nil {
		return nil, model.ErrCustomerNotFound
	}
	if current.ArchivedAt != nil {
		return nil, model.ErrCustomerArchived
	}

	name := req.Name
	if name != nil {
		n := strings.TrimSpace(*name)
		if n == "" {
			return nil, model.ErrCustomerNameEmpty
		}
		name = &n
	}

	cust, err := s.repo.UpdateCustomer(ctx, customerID, businessID, name, trimmed(req.Phone), normalizedEmail(req.Email), req.PreferredContact, trimmed(req.InternalNotes))
	if err != nil {
		return nil, err
	}

	s.recordEvent(ctx, businessID, customerID, userID, "updated")
	return toResponse(cust), nil
}

func (s *Service) ArchiveCustomer(ctx context.Context, customerID, businessID, userID string) error {
	if err := s.repo.ArchiveCustomer(ctx, customerID, businessID); err != nil {
		return err
	}
	s.recordEvent(ctx, businessID, customerID, userID, "archived")
	return nil
}

func (s *Service) RestoreCustomer(ctx context.Context, customerID, businessID, userID string) error {
	if err := s.repo.RestoreCustomer(ctx, customerID, businessID); err != nil {
		return err
	}
	s.recordEvent(ctx, businessID, customerID, userID, "restored")
	return nil
}
