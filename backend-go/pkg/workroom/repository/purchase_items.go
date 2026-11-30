package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/jpunique/clare-vogue/backend/pkg/workroom/model"
)

func (r *postgresRepository) CreatePurchaseItem(ctx context.Context, businessID, name string, quantity int, unitPrice float64) (*model.PurchaseItem, error) {
	const query = `
		INSERT INTO purchase_items (business_id, name, quantity, unit_price, status, created_at)
		VALUES ($1, $2, $3, $4, 'pending', NOW())
		RETURNING id, business_id, name, quantity, unit_price, status, created_at
	`

	var item model.PurchaseItem
	err := r.db.Pool().QueryRow(ctx, query, businessID, name, quantity, unitPrice).Scan(
		&item.ID, &item.BusinessID, &item.Name, &item.Quantity, &item.UnitPrice, &item.Status, &item.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create purchase item: %w", err)
	}

	return &item, nil
}

func (r *postgresRepository) ListPurchaseItems(ctx context.Context, businessID string, limit, offset int) ([]*model.PurchaseItem, error) {
	const query = `
		SELECT id, business_id, name, quantity, unit_price, status, created_at
		FROM purchase_items
		WHERE business_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := r.db.Pool().Query(ctx, query, businessID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list purchase items: %w", err)
	}
	defer rows.Close()

	var items []*model.PurchaseItem
	for rows.Next() {
		var item model.PurchaseItem
		if err := rows.Scan(&item.ID, &item.BusinessID, &item.Name, &item.Quantity, &item.UnitPrice, &item.Status, &item.CreatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan purchase item: %w", err)
		}
		items = append(items, &item)
	}

	return items, rows.Err()
}

func (r *postgresRepository) GetPurchaseItem(ctx context.Context, itemID, businessID string) (*model.PurchaseItem, error) {
	const query = `
		SELECT id, business_id, name, quantity, unit_price, status, created_at
		FROM purchase_items
		WHERE id = $1 AND business_id = $2
	`

	var item model.PurchaseItem
	err := r.db.Pool().QueryRow(ctx, query, itemID, businessID).Scan(
		&item.ID, &item.BusinessID, &item.Name, &item.Quantity, &item.UnitPrice, &item.Status, &item.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get purchase item: %w", err)
	}

	return &item, nil
}

func (r *postgresRepository) UpdatePurchaseItem(ctx context.Context, itemID, businessID, name string, quantity int, unitPrice float64) (*model.PurchaseItem, error) {
	const query = `
		UPDATE purchase_items
		SET name = $1, quantity = $2, unit_price = $3
		WHERE id = $4 AND business_id = $5
		RETURNING id, business_id, name, quantity, unit_price, status, created_at
	`

	var item model.PurchaseItem
	err := r.db.Pool().QueryRow(ctx, query, name, quantity, unitPrice, itemID, businessID).Scan(
		&item.ID, &item.BusinessID, &item.Name, &item.Quantity, &item.UnitPrice, &item.Status, &item.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to update purchase item: %w", err)
	}

	return &item, nil
}

func (r *postgresRepository) DeletePurchaseItem(ctx context.Context, itemID, businessID string) error {
	const query = `DELETE FROM purchase_items WHERE id = $1 AND business_id = $2`
	_, err := r.db.Pool().Exec(ctx, query, itemID, businessID)
	return err
}
