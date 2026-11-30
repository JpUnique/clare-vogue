package model

import "errors"

var ErrOrderNotFound = errors.New("order not found")

// Order is the persisted order record.
type Order struct {
	ID         string
	BusinessID string
	CustomerID string
	Status     string
	CreatedAt  string
	UpdatedAt  string
}

type OrderResponse struct {
	ID         string `json:"id"`
	CustomerID string `json:"customerId"`
	Status     string `json:"status"`
	CreatedAt  string `json:"createdAt"`
	UpdatedAt  string `json:"updatedAt"`
}

type CreateOrderRequest struct {
	CustomerID string `json:"customerId" binding:"required"`
}
