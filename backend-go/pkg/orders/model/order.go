package model

import (
	"errors"
	"time"
)

var ErrOrderNotFound = errors.New("order not found")

// Order is the persisted order record.
type Order struct {
	ID         string
	BusinessID string
	CustomerID string
	Reference  string
	OrderDate  time.Time
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

type OrderResponse struct {
	ID         string    `json:"id"`
	CustomerID string    `json:"customerId"`
	Reference  string    `json:"reference"`
	OrderDate  time.Time `json:"orderDate"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
}

type CreateOrderRequest struct {
	CustomerID string `json:"customerId" binding:"required"`
}
