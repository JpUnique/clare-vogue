package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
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

type postgresRepository struct{ db *database.DB }

func New(db *database.DB) Repository { return &postgresRepository{db: db} }

func (r *postgresRepository) Create(ctx context.Context, businessID, customerID string) (*model.Order, error) {
	id := uuid.NewString()
	compactID := strings.ReplaceAll(id, "-", "")
	reference := "CV-" + strings.ToUpper(compactID[:12])
	var order model.Order
	err := r.db.WithRLSContext(ctx, "", businessID, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `
			INSERT INTO orders (id, business_id, customer_id, reference, order_date)
			VALUES ($1, $2, $3, $4, NOW())
			RETURNING id, business_id, customer_id, reference, order_date, created_at, updated_at
		`, id, businessID, customerID, reference).Scan(
			&order.ID, &order.BusinessID, &order.CustomerID, &order.Reference,
			&order.OrderDate, &order.CreatedAt, &order.UpdatedAt,
		)
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create order: %w", err)
	}
	return &order, nil
}

func (r *postgresRepository) List(ctx context.Context, businessID string, limit, offset int) ([]*model.Order, error) {
	orders := make([]*model.Order, 0)
	err := r.db.WithRLSContext(ctx, "", businessID, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT id, business_id, customer_id, reference, order_date, created_at, updated_at
			FROM orders WHERE business_id = $1
			ORDER BY order_date DESC, id DESC LIMIT $2 OFFSET $3
		`, businessID, limit, offset)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var order model.Order
			if err := rows.Scan(&order.ID, &order.BusinessID, &order.CustomerID, &order.Reference,
				&order.OrderDate, &order.CreatedAt, &order.UpdatedAt); err != nil {
				return err
			}
			orders = append(orders, &order)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list orders: %w", err)
	}
	return orders, nil
}

func (r *postgresRepository) Get(ctx context.Context, orderID, businessID string) (*model.Order, error) {
	var order model.Order
	err := r.db.WithRLSContext(ctx, "", businessID, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `
			SELECT id, business_id, customer_id, reference, order_date, created_at, updated_at
			FROM orders WHERE id = $1 AND business_id = $2
		`, orderID, businessID).Scan(
			&order.ID, &order.BusinessID, &order.CustomerID, &order.Reference,
			&order.OrderDate, &order.CreatedAt, &order.UpdatedAt,
		)
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get order: %w", err)
	}
	return &order, nil
}
