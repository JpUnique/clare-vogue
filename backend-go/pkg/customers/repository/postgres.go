package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/jpunique/clare-vogue/backend/pkg/customers/model"
	"github.com/jpunique/clare-vogue/backend/pkg/database"
)

type postgres struct {
	db *database.DB
}

// New returns the pgx-backed customers repository.
func New(db *database.DB) Repository {
	return &postgres{db: db}
}

const customerColumns = `id, business_id, name, phone, email, archived_at, created_at, updated_at, preferred_contact, internal_notes`

func scanCustomer(row pgx.Row) (*model.Customer, error) {
	var c model.Customer
	err := row.Scan(&c.ID, &c.BusinessID, &c.Name, &c.Phone, &c.Email, &c.ArchivedAt, &c.CreatedAt, &c.UpdatedAt, &c.PreferredContact, &c.InternalNotes)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *postgres) CreateCustomer(ctx context.Context, businessID, name string, phone, email, preferredContact, internalNotes *string) (*model.Customer, error) {
	const query = `
		INSERT INTO customers (business_id, name, phone, email, preferred_contact, internal_notes, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, NOW(), NOW())
		RETURNING ` + customerColumns

	var cust *model.Customer
	err := r.db.WithRLSContext(ctx, "", businessID, func(tx pgx.Tx) error {
		var err error
		cust, err = scanCustomer(tx.QueryRow(ctx, query, businessID, name, phone, email, preferredContact, internalNotes))
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create customer: %w", err)
	}
	return cust, nil
}

func (r *postgres) ListCustomers(ctx context.Context, businessID string, search *string, includeArchived bool, limit, offset int) ([]*model.Customer, error) {
	query := `
		SELECT ` + customerColumns + `
		FROM customers
		WHERE business_id = $1
	`
	args := []interface{}{businessID}

	if !includeArchived {
		query += ` AND archived_at IS NULL`
	}

	if search != nil && *search != "" {
		query += ` AND (name ILIKE $` + fmt.Sprintf("%d", len(args)+1) + ` OR phone ILIKE $` + fmt.Sprintf("%d", len(args)+1) + ` OR email ILIKE $` + fmt.Sprintf("%d", len(args)+1) + `)`
		args = append(args, "%"+*search+"%")
	}

	query += ` ORDER BY updated_at DESC, id DESC LIMIT $` + fmt.Sprintf("%d", len(args)+1) + ` OFFSET $` + fmt.Sprintf("%d", len(args)+2)
	args = append(args, limit, offset)

	customers := make([]*model.Customer, 0)
	err := r.db.WithRLSContext(ctx, "", businessID, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, query, args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			cust, err := scanCustomer(rows)
			if err != nil {
				return fmt.Errorf("failed to scan customer: %w", err)
			}
			customers = append(customers, cust)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list customers: %w", err)
	}
	return customers, nil
}

func (r *postgres) GetCustomer(ctx context.Context, customerID, businessID string) (*model.Customer, error) {
	const query = `
		SELECT ` + customerColumns + `
		FROM customers
		WHERE id = $1 AND business_id = $2
	`

	var cust *model.Customer
	err := r.db.WithRLSContext(ctx, "", businessID, func(tx pgx.Tx) error {
		var err error
		cust, err = scanCustomer(tx.QueryRow(ctx, query, customerID, businessID))
		return err
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get customer: %w", err)
	}
	return cust, nil
}

func (r *postgres) UpdateCustomer(ctx context.Context, customerID, businessID string, name, phone, email, preferredContact, internalNotes *string) (*model.Customer, error) {
	const query = `
		UPDATE customers
		SET name = COALESCE($1, name),
		    phone = COALESCE($2, phone),
		    email = COALESCE($3, email),
		    preferred_contact = COALESCE($4, preferred_contact),
		    internal_notes = COALESCE($5, internal_notes),
		    updated_at = NOW()
		WHERE id = $6 AND business_id = $7
		RETURNING ` + customerColumns

	var cust *model.Customer
	err := r.db.WithRLSContext(ctx, "", businessID, func(tx pgx.Tx) error {
		var err error
		cust, err = scanCustomer(tx.QueryRow(ctx, query, name, phone, email, preferredContact, internalNotes, customerID, businessID))
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("failed to update customer: %w", err)
	}
	return cust, nil
}

func (r *postgres) ArchiveCustomer(ctx context.Context, customerID, businessID string) error {
	const query = `UPDATE customers SET archived_at = NOW(), updated_at = NOW() WHERE id = $1 AND business_id = $2`
	return r.db.WithRLSContext(ctx, "", businessID, func(tx pgx.Tx) error { _, err := tx.Exec(ctx, query, customerID, businessID); return err })
}

func (r *postgres) RestoreCustomer(ctx context.Context, customerID, businessID string) error {
	const query = `UPDATE customers SET archived_at = NULL, updated_at = NOW() WHERE id = $1 AND business_id = $2`
	return r.db.WithRLSContext(ctx, "", businessID, func(tx pgx.Tx) error { _, err := tx.Exec(ctx, query, customerID, businessID); return err })
}

func (r *postgres) CreateCustomerEvent(ctx context.Context, businessID, customerID, actorID, eventType, metadata string) (string, error) {
	const query = `
		INSERT INTO customer_events (business_id, customer_id, actor_id, event_type, metadata)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at
	`

	var eventID string
	var createdAt string
	err := r.db.WithRLSContext(ctx, actorID, businessID, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, query, businessID, customerID, actorID, eventType, metadata).Scan(&eventID, &createdAt)
	})
	if err != nil {
		return "", fmt.Errorf("failed to create customer event: %w", err)
	}
	return eventID, nil
}
