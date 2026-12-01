package service

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"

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
		ID: item.ID, Name: item.Name, Category: item.Category, Quantity: item.Quantity,
		Unit: item.Unit, UnitPrice: item.UnitPrice, Supplier: item.Supplier,
		Status: item.Status, OrderID: item.OrderID, OrderReference: item.OrderReference,
		CreatedAt: item.CreatedAt,
	}
}

func validatePositiveNumber(label, value string, allowZero bool) error {
	n, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
	if err != nil || math.IsNaN(n) || math.IsInf(n, 0) || n < 0 || (!allowZero && n == 0) {
		return fmt.Errorf("%s must be a valid %s number", label, map[bool]string{true: "non-negative", false: "positive"}[allowZero])
	}
	return nil
}

func (s *Service) CreatePurchaseItem(ctx context.Context, businessID, userID string, in model.CreatePurchaseItemRequest) (*model.PurchaseItemResponse, error) {
	in.Name, in.Category, in.Unit = strings.TrimSpace(in.Name), strings.TrimSpace(in.Category), strings.TrimSpace(in.Unit)
	if in.Name == "" || in.Category == "" || in.Unit == "" {
		return nil, fmt.Errorf("name, category, and unit are required")
	}
	if err := validatePositiveNumber("quantity", in.Quantity, false); err != nil {
		return nil, err
	}
	if err := validatePositiveNumber("unit price", in.UnitPrice, true); err != nil {
		return nil, err
	}
	if in.Supplier != nil {
		*in.Supplier = strings.TrimSpace(*in.Supplier)
		if *in.Supplier == "" {
			in.Supplier = nil
		}
	}
	if in.OrderID != nil && !IsUUID(*in.OrderID) {
		return nil, model.BadRequest("orderId must be a UUID")
	}

	item, err := s.repo.CreatePurchaseItem(ctx, businessID, userID, in)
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

func (s *Service) UpdatePurchaseItem(ctx context.Context, itemID, businessID string, in model.UpdatePurchaseItemRequest) (*model.PurchaseItemResponse, error) {
	if in.Name == nil && in.Category == nil && in.Quantity == nil && in.Unit == nil && in.UnitPrice == nil && in.Supplier == nil && in.OrderID == nil && in.Status == nil {
		return nil, model.BadRequest("Provide at least one field to update.")
	}
	if in.Name != nil && strings.TrimSpace(*in.Name) == "" {
		return nil, model.BadRequest("name is required")
	}
	if in.Category != nil && strings.TrimSpace(*in.Category) == "" {
		return nil, model.BadRequest("category is required")
	}
	if in.Unit != nil && strings.TrimSpace(*in.Unit) == "" {
		return nil, model.BadRequest("unit is required")
	}
	if in.Quantity != nil {
		if err := validatePositiveNumber("quantity", *in.Quantity, false); err != nil {
			return nil, err
		}
	}
	if in.UnitPrice != nil {
		if err := validatePositiveNumber("unit price", *in.UnitPrice, true); err != nil {
			return nil, err
		}
	}
	if in.Status != nil && *in.Status != "to_buy" && *in.Status != "ordered" && *in.Status != "received" {
		return nil, model.BadRequest("status must be to_buy, ordered, or received")
	}
	if in.OrderID != nil && *in.OrderID != "" && !IsUUID(*in.OrderID) {
		return nil, model.BadRequest("orderId must be a UUID")
	}
	item, err := s.repo.UpdatePurchaseItem(ctx, itemID, businessID, in)
	if err != nil {
		return nil, err
	}
	return toItemResponse(item), nil
}

func (s *Service) DeletePurchaseItem(ctx context.Context, itemID, businessID string) error {
	return s.repo.DeletePurchaseItem(ctx, itemID, businessID)
}
