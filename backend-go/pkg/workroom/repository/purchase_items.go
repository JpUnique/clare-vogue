package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/jpunique/clare-vogue/backend/pkg/workroom/model"
)

const purchaseItemSelect = `
	SELECT pi.id, pi.business_id, pi.name, pi.category, pi.quantity::text, pi.unit,
		pi.unit_price::text, pi.supplier, pi.status::text, pi.order_id::text,
		o.reference, pi.created_at::text
	FROM purchase_items pi
	LEFT JOIN orders o ON o.id = pi.order_id AND o.business_id = pi.business_id
`

func scanPurchaseItem(row pgx.Row) (*model.PurchaseItem, error) {
	var item model.PurchaseItem
	if err := row.Scan(&item.ID, &item.BusinessID, &item.Name, &item.Category, &item.Quantity,
		&item.Unit, &item.UnitPrice, &item.Supplier, &item.Status, &item.OrderID,
		&item.OrderReference, &item.CreatedAt); err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *postgresRepository) CreatePurchaseItem(ctx context.Context, businessID, userID string, in model.CreatePurchaseItemRequest) (*model.PurchaseItem, error) {
	var item *model.PurchaseItem
	err := r.db.WithRLSContext(ctx, userID, businessID, func(tx pgx.Tx) error {
		var id string
		err := tx.QueryRow(ctx, `
			INSERT INTO purchase_items
				(business_id, order_id, name, category, quantity, unit, unit_price, supplier, created_by)
			VALUES ($1, $2, $3, $4, $5::numeric, $6, $7::numeric, $8, $9)
			RETURNING id::text
		`, businessID, in.OrderID, in.Name, in.Category, in.Quantity, in.Unit, in.UnitPrice, in.Supplier, userID).Scan(&id)
		if err != nil {
			return err
		}
		item, err = scanPurchaseItem(tx.QueryRow(ctx, purchaseItemSelect+` WHERE pi.id = $1 AND pi.business_id = $2`, id, businessID))
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create purchase item: %w", err)
	}
	return item, nil
}

func (r *postgresRepository) ListPurchaseItems(ctx context.Context, businessID string, limit, offset int) ([]*model.PurchaseItem, error) {
	items := make([]*model.PurchaseItem, 0)
	err := r.db.WithRLSContext(ctx, "", businessID, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, purchaseItemSelect+`
			WHERE pi.business_id = $1
			ORDER BY pi.created_at DESC, pi.id DESC LIMIT $2 OFFSET $3
		`, businessID, limit, offset)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			item, err := scanPurchaseItem(rows)
			if err != nil {
				return err
			}
			items = append(items, item)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list purchase items: %w", err)
	}
	return items, nil
}

func (r *postgresRepository) GetPurchaseItem(ctx context.Context, itemID, businessID string) (*model.PurchaseItem, error) {
	var item *model.PurchaseItem
	err := r.db.WithRLSContext(ctx, "", businessID, func(tx pgx.Tx) error {
		var err error
		item, err = scanPurchaseItem(tx.QueryRow(ctx, purchaseItemSelect+` WHERE pi.id = $1 AND pi.business_id = $2`, itemID, businessID))
		return err
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get purchase item: %w", err)
	}
	return item, nil
}

func (r *postgresRepository) UpdatePurchaseItem(ctx context.Context, itemID, businessID string, in model.UpdatePurchaseItemRequest) (*model.PurchaseItem, error) {
	var item *model.PurchaseItem
	err := r.db.WithRLSContext(ctx, "", businessID, func(tx pgx.Tx) error {
		var err error
		_, err = tx.Exec(ctx, `
			UPDATE purchase_items SET
				name = COALESCE($1, name), category = COALESCE($2, category),
				quantity = COALESCE($3::numeric, quantity), unit = COALESCE($4, unit),
				unit_price = COALESCE($5::numeric, unit_price), supplier = COALESCE($6, supplier),
				order_id = COALESCE($7::uuid, order_id), status = COALESCE($8::purchase_item_status, status),
				updated_at = NOW()
			WHERE id = $9 AND business_id = $10
		`, in.Name, in.Category, in.Quantity, in.Unit, in.UnitPrice, in.Supplier, in.OrderID, in.Status, itemID, businessID)
		if err != nil {
			return err
		}
		item, err = scanPurchaseItem(tx.QueryRow(ctx, purchaseItemSelect+` WHERE pi.id = $1 AND pi.business_id = $2`, itemID, businessID))
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("failed to update purchase item: %w", err)
	}
	return item, nil
}

func (r *postgresRepository) DeletePurchaseItem(ctx context.Context, itemID, businessID string) error {
	return r.db.WithRLSContext(ctx, "", businessID, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `DELETE FROM purchase_items WHERE id = $1 AND business_id = $2`, itemID, businessID)
		return err
	})
}
