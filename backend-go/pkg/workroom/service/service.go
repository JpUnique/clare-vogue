package service

import (
	"context"
	"fmt"

	"github.com/jpunique/clare-vogue/backend/pkg/workroom/model"
	"github.com/jpunique/clare-vogue/backend/pkg/workroom/repository"
)

type Service struct {
	repo repository.Repository
}

func New(repo repository.Repository) *Service {
	return &Service{repo: repo}
}

func toItemResponse(item *model.PurchaseItem) *model.PurchaseItemResponse {
	return &model.PurchaseItemResponse{
		ID:        item.ID,
		Name:      item.Name,
		Quantity:  item.Quantity,
		UnitPrice: item.UnitPrice,
		Status:    item.Status,
		CreatedAt: item.CreatedAt,
	}
}

func validatePurchaseItem(name string, quantity int, unitPrice float64) error {
	if name == "" {
		return fmt.Errorf("item name is required")
	}
	if quantity <= 0 {
		return fmt.Errorf("quantity must be greater than 0")
	}
	if unitPrice < 0 {
		return fmt.Errorf("unit price cannot be negative")
	}
	return nil
}

func (s *Service) CreatePurchaseItem(ctx context.Context, businessID, name string, quantity int, unitPrice float64) (*model.PurchaseItemResponse, error) {
	if err := validatePurchaseItem(name, quantity, unitPrice); err != nil {
		return nil, err
	}

	item, err := s.repo.CreatePurchaseItem(ctx, businessID, name, quantity, unitPrice)
	if err != nil {
		return nil, err
	}
	return toItemResponse(item), nil
}

func (s *Service) ListPurchaseItems(ctx context.Context, businessID string, limit, offset int) ([]*model.PurchaseItemResponse, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}

	items, err := s.repo.ListPurchaseItems(ctx, businessID, limit, offset)
	if err != nil {
		return nil, err
	}

	var responses []*model.PurchaseItemResponse
	for _, item := range items {
		responses = append(responses, toItemResponse(item))
	}
	return responses, nil
}

func (s *Service) GetPurchaseItem(ctx context.Context, itemID, businessID string) (*model.PurchaseItemResponse, error) {
	item, err := s.repo.GetPurchaseItem(ctx, itemID, businessID)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, fmt.Errorf("purchase item not found")
	}
	return toItemResponse(item), nil
}

func (s *Service) UpdatePurchaseItem(ctx context.Context, itemID, businessID, name string, quantity int, unitPrice float64) (*model.PurchaseItemResponse, error) {
	if err := validatePurchaseItem(name, quantity, unitPrice); err != nil {
		return nil, err
	}

	item, err := s.repo.UpdatePurchaseItem(ctx, itemID, businessID, name, quantity, unitPrice)
	if err != nil {
		return nil, err
	}
	return toItemResponse(item), nil
}

func (s *Service) DeletePurchaseItem(ctx context.Context, itemID, businessID string) error {
	return s.repo.DeletePurchaseItem(ctx, itemID, businessID)
}
