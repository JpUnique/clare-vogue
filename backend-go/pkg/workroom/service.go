package workroom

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

type PurchaseItemResponse struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	Quantity  int     `json:"quantity"`
	UnitPrice float64 `json:"unitPrice"`
	Status    string  `json:"status"`
	CreatedAt string  `json:"createdAt"`
}

func (s *Service) CreatePurchaseItem(ctx context.Context, businessID, name string, quantity int, unitPrice float64) (*PurchaseItemResponse, error) {
	if name == "" {
		return nil, fmt.Errorf("item name is required")
	}
	if quantity <= 0 {
		return nil, fmt.Errorf("quantity must be greater than 0")
	}
	if unitPrice < 0 {
		return nil, fmt.Errorf("unit price cannot be negative")
	}

	item, err := s.db.CreatePurchaseItem(ctx, businessID, name, quantity, unitPrice)
	if err != nil {
		return nil, err
	}

	return &PurchaseItemResponse{
		ID:        item.ID,
		Name:      item.Name,
		Quantity:  item.Quantity,
		UnitPrice: item.UnitPrice,
		Status:    item.Status,
		CreatedAt: item.CreatedAt,
	}, nil
}

func (s *Service) ListPurchaseItems(ctx context.Context, businessID string, limit, offset int) ([]*PurchaseItemResponse, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}

	items, err := s.db.ListPurchaseItems(ctx, businessID, limit, offset)
	if err != nil {
		return nil, err
	}

	var responses []*PurchaseItemResponse
	for _, item := range items {
		responses = append(responses, &PurchaseItemResponse{
			ID:        item.ID,
			Name:      item.Name,
			Quantity:  item.Quantity,
			UnitPrice: item.UnitPrice,
			Status:    item.Status,
			CreatedAt: item.CreatedAt,
		})
	}

	return responses, nil
}

func (s *Service) GetPurchaseItem(ctx context.Context, itemID, businessID string) (*PurchaseItemResponse, error) {
	item, err := s.db.GetPurchaseItem(ctx, itemID, businessID)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, fmt.Errorf("purchase item not found")
	}

	return &PurchaseItemResponse{
		ID:        item.ID,
		Name:      item.Name,
		Quantity:  item.Quantity,
		UnitPrice: item.UnitPrice,
		Status:    item.Status,
		CreatedAt: item.CreatedAt,
	}, nil
}

func (s *Service) UpdatePurchaseItem(ctx context.Context, itemID, businessID, name string, quantity int, unitPrice float64) (*PurchaseItemResponse, error) {
	if name == "" {
		return nil, fmt.Errorf("item name is required")
	}
	if quantity <= 0 {
		return nil, fmt.Errorf("quantity must be greater than 0")
	}
	if unitPrice < 0 {
		return nil, fmt.Errorf("unit price cannot be negative")
	}

	item, err := s.db.UpdatePurchaseItem(ctx, itemID, businessID, name, quantity, unitPrice)
	if err != nil {
		return nil, err
	}

	return &PurchaseItemResponse{
		ID:        item.ID,
		Name:      item.Name,
		Quantity:  item.Quantity,
		UnitPrice: item.UnitPrice,
		Status:    item.Status,
		CreatedAt: item.CreatedAt,
	}, nil
}

func (s *Service) DeletePurchaseItem(ctx context.Context, itemID, businessID string) error {
	return s.db.DeletePurchaseItem(ctx, itemID, businessID)
}
