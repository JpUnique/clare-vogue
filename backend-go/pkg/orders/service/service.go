package service

import (
	"context"

	"github.com/jpunique/clare-vogue/backend/pkg/orders/model"
	"github.com/jpunique/clare-vogue/backend/pkg/orders/repository"
)

type Service struct {
	repo repository.Repository
}

func New(repo repository.Repository) *Service {
	return &Service{repo: repo}
}

func toResponse(o *model.Order) *model.OrderResponse {
	return &model.OrderResponse{
		ID:         o.ID,
		CustomerID: o.CustomerID,
		Reference:  o.Reference,
		OrderDate:  o.OrderDate,
		CreatedAt:  o.CreatedAt,
		UpdatedAt:  o.UpdatedAt,
	}
}

func (s *Service) CreateOrder(ctx context.Context, businessID, customerID string) (*model.OrderResponse, error) {
	order, err := s.repo.Create(ctx, businessID, customerID)
	if err != nil {
		return nil, err
	}
	return toResponse(order), nil
}

func (s *Service) ListOrders(ctx context.Context, businessID string, limit, offset int) ([]*model.OrderResponse, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}

	orders, err := s.repo.List(ctx, businessID, limit, offset)
	if err != nil {
		return nil, err
	}

	var responses []*model.OrderResponse
	for _, order := range orders {
		responses = append(responses, toResponse(order))
	}
	return responses, nil
}

func (s *Service) GetOrder(ctx context.Context, orderID, businessID string) (*model.OrderResponse, error) {
	order, err := s.repo.Get(ctx, orderID, businessID)
	if err != nil {
		return nil, err
	}
	if order == nil {
		return nil, model.ErrOrderNotFound
	}
	return toResponse(order), nil
}
