package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/jpunique/clare-vogue/backend/pkg/database"
	"github.com/jpunique/clare-vogue/backend/pkg/orders/model"
)

// Repository is the persistence contract for orders.
type Repository interface {
	Create(ctx context.Context, businessID, customerID string) (*model.Order, error)
	List(ctx context.Context, businessID string, limit, offset int) ([]*model.Order, error)
	Get(ctx context.Context, orderID, businessID string) (*model.Order, error)
}

type postgresRepository struct {
	db *database.DB
}

func New(db *database.DB) Repository {
	return &postgresRepository{db: db}
}

func (r *postgresRepository) Create(ctx context.Context, businessID, customerID string) (*model.Order, error) {
	const query = `
		INSERT INTO orders (business_id, customer_id, status, created_at, updated_at)
		VALUES ($1, $2, 'pending', NOW(), NOW())
		RETURNING id, business_id, customer_id, status, created_at, updated_at
	`

	var order model.Order
	err := r.db.Pool().QueryRow(ctx, query, businessID, customerID).Scan(
		&order.ID, &order.BusinessID, &order.CustomerID, &order.Status, &order.CreatedAt, &order.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create order: %w", err)
	}

	return &order, nil
}

func (r *postgresRepository) List(ctx context.Context, businessID string, limit, offset int) ([]*model.Order, error) {
	const query = `
		SELECT id, business_id, customer_id, status, created_at, updated_at
		FROM orders
		WHERE business_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := r.db.Pool().Query(ctx, query, businessID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list orders: %w", err)
	}
	defer rows.Close()

	var orders []*model.Order
	for rows.Next() {
		var order model.Order
		if err := rows.Scan(&order.ID, &order.BusinessID, &order.CustomerID, &order.Status, &order.CreatedAt, &order.UpdatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan order: %w", err)
		}
		orders = append(orders, &order)
	}

	return orders, rows.Err()
}

func (r *postgresRepository) Get(ctx context.Context, orderID, businessID string) (*model.Order, error) {
	const query = `
		SELECT id, business_id, customer_id, status, created_at, updated_at
		FROM orders
		WHERE id = $1 AND business_id = $2
	`

	var order model.Order
	err := r.db.Pool().QueryRow(ctx, query, orderID, businessID).Scan(
		&order.ID, &order.BusinessID, &order.CustomerID, &order.Status, &order.CreatedAt, &order.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get order: %w", err)
	}

	return &order, nil
}
