package orders

import (
	"context"
	"fmt"

	"github.com/jpunique/clare-vogue/backend/pkg/database"
)

type Service struct {
	db *database.DB
}

func NewService(db *database.DB) *Service {
	return &Service{db: db}
}

type OrderResponse struct {
	ID         string `json:"id"`
	CustomerID string `json:"customerId"`
	Status     string `json:"status"`
	CreatedAt  string `json:"createdAt"`
	UpdatedAt  string `json:"updatedAt"`
}

func (s *Service) CreateOrder(ctx context.Context, businessID, customerID string) (*OrderResponse, error) {
	order, err := s.db.CreateOrder(ctx, businessID, customerID)
	if err != nil {
		return nil, err
	}

	return &OrderResponse{
		ID:         order.ID,
		CustomerID: order.CustomerID,
		Status:     order.Status,
		CreatedAt:  order.CreatedAt,
		UpdatedAt:  order.UpdatedAt,
	}, nil
}

func (s *Service) ListOrders(ctx context.Context, businessID string, limit, offset int) ([]*OrderResponse, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}

	orders, err := s.db.ListOrders(ctx, businessID, limit, offset)
	if err != nil {
		return nil, err
	}

	var responses []*OrderResponse
	for _, order := range orders {
		responses = append(responses, &OrderResponse{
			ID:         order.ID,
			CustomerID: order.CustomerID,
			Status:     order.Status,
			CreatedAt:  order.CreatedAt,
			UpdatedAt:  order.UpdatedAt,
		})
	}

	return responses, nil
}

func (s *Service) GetOrder(ctx context.Context, orderID, businessID string) (*OrderResponse, error) {
	order, err := s.db.GetOrder(ctx, orderID, businessID)
	if err != nil {
		return nil, err
	}
	if order == nil {
		return nil, fmt.Errorf("order not found")
	}

	return &OrderResponse{
		ID:         order.ID,
		CustomerID: order.CustomerID,
		Status:     order.Status,
		CreatedAt:  order.CreatedAt,
		UpdatedAt:  order.UpdatedAt,
	}, nil
}
