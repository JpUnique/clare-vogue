package database

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

// AuthAccount represents an authenticated user account.
type AuthAccount struct {
	UserID       string
	Username     string
	Email        string
	PasswordHash string
	FullName     string
	Phone        string
	CreatedAt    time.Time
}

// PasswordResetToken represents a password reset token record.
type PasswordResetToken struct {
	UserID    string
	ExpiresAt int64
}

// ResolveAuthAccountEmail retrieves email by username.
//
// SQL: SELECT email FROM auth_account_profiles WHERE username = $1 LIMIT 1
func (db *DB) ResolveAuthAccountEmail(ctx context.Context, username string) (string, error) {
	const query = `
		SELECT email
		FROM auth_account_profiles
		WHERE username = $1
		LIMIT 1
	`

	var email string
	err := db.pool.QueryRow(ctx, query, username).Scan(&email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", nil
		}
		return "", fmt.Errorf("failed to resolve auth account email: %w", err)
	}

	return email, nil
}

// GetAuthAccountByEmail retrieves account details by email.
//
// SQL: SELECT user_id, username, email, full_name, phone, password_hash, created_at
//
//	FROM auth_account_profiles WHERE email = $1 LIMIT 1
func (db *DB) GetAuthAccountByEmail(ctx context.Context, email string) (*AuthAccount, error) {
	const query = `
		SELECT user_id, username, email, full_name, phone, password_hash, created_at
		FROM auth_account_profiles
		WHERE email = $1
		LIMIT 1
	`

	var account AuthAccount
	err := db.pool.QueryRow(ctx, query, email).Scan(
		&account.UserID,
		&account.Username,
		&account.Email,
		&account.FullName,
		&account.Phone,
		&account.PasswordHash,
		&account.CreatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get auth account by email: %w", err)
	}

	return &account, nil
}

// CreateAuthAccountWithPassword creates a new auth account with password.
//
// SQL: INSERT INTO auth_account_profiles
//
//	(user_id, username, email, full_name, phone, password_hash)
//	VALUES ($1, $2, $3, $4, $5, $6)
func (db *DB) CreateAuthAccountWithPassword(ctx context.Context, profile struct {
	UserID       string
	Username     string
	Email        string
	FullName     string
	Phone        string
	PasswordHash string
}) error {
	const query = `
		INSERT INTO auth_account_profiles
		(user_id, username, email, full_name, phone, password_hash)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (user_id) DO NOTHING
	`

	if _, err := db.pool.Exec(ctx, query,
		profile.UserID,
		profile.Username,
		profile.Email,
		profile.FullName,
		profile.Phone,
		profile.PasswordHash,
	); err != nil {
		return fmt.Errorf("failed to create auth account with password: %w", err)
	}

	return nil
}

// UpdateAuthAccountPassword updates the password hash for an account.
//
// SQL: UPDATE auth_account_profiles
//
//	SET password_hash = $1
//	WHERE email = $2
func (db *DB) UpdateAuthAccountPassword(ctx context.Context, email, passwordHash string) error {
	const query = `
		UPDATE auth_account_profiles
		SET password_hash = $1
		WHERE email = $2
	`

	if _, err := db.pool.Exec(ctx, query, passwordHash, email); err != nil {
		return fmt.Errorf("failed to update auth account password: %w", err)
	}

	return nil
}

// CreatePasswordResetToken creates a new password reset token.
//
// SQL: INSERT INTO password_reset_tokens
//
//	(user_id, token, expires_at, created_at)
//	VALUES ($1, $2, to_timestamp($3), NOW())
func (db *DB) CreatePasswordResetToken(ctx context.Context, userID, token string, expiresAt int64) error {
	const query = `
		INSERT INTO password_reset_tokens (user_id, token, expires_at, created_at)
		VALUES ($1, $2, to_timestamp($3), NOW())
	`

	if _, err := db.pool.Exec(ctx, query, userID, token, expiresAt); err != nil {
		return fmt.Errorf("failed to create password reset token: %w", err)
	}

	return nil
}

// GetPasswordResetToken retrieves a password reset token by token string.
//
// SQL: SELECT user_id, EXTRACT(EPOCH FROM expires_at)
//
//	FROM password_reset_tokens WHERE token = $1 LIMIT 1
func (db *DB) GetPasswordResetToken(ctx context.Context, token string) (*PasswordResetToken, error) {
	const query = `
		SELECT user_id, EXTRACT(EPOCH FROM expires_at)
		FROM password_reset_tokens
		WHERE token = $1
		LIMIT 1
	`

	var resetToken PasswordResetToken
	var expiresAtEpoch float64

	err := db.pool.QueryRow(ctx, query, token).Scan(&resetToken.UserID, &expiresAtEpoch)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get password reset token: %w", err)
	}

	resetToken.ExpiresAt = int64(expiresAtEpoch * 1000)
	return &resetToken, nil
}

// DeletePasswordResetToken deletes a password reset token.
//
// SQL: DELETE FROM password_reset_tokens WHERE token = $1
func (db *DB) DeletePasswordResetToken(ctx context.Context, token string) error {
	const query = `
		DELETE FROM password_reset_tokens WHERE token = $1
	`

	if _, err := db.pool.Exec(ctx, query, token); err != nil {
		return fmt.Errorf("failed to delete password reset token: %w", err)
	}

	return nil
}

// Customer represents a customer record.
type Customer struct {
	ID               string
	BusinessID       string
	Name             string
	Phone            *string
	Email            *string
	ArchivedAt       *string
	CreatedAt        string
	UpdatedAt        string
	PreferredContact *string
	InternalNotes    *string
}

// CreateCustomer creates a new customer.
//
// SQL: INSERT INTO customers (business_id, name, phone, email, preferred_contact, internal_notes, created_at, updated_at) VALUES (...)
func (db *DB) CreateCustomer(ctx context.Context, businessID, name string, phone, email, preferredContact, internalNotes *string) (*Customer, error) {
	const query = `
		INSERT INTO customers (business_id, name, phone, email, preferred_contact, internal_notes, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, NOW(), NOW())
		RETURNING id, business_id, name, phone, email, archived_at, created_at, updated_at, preferred_contact, internal_notes
	`

	var cust Customer
	err := db.pool.QueryRow(ctx, query, businessID, name, phone, email, preferredContact, internalNotes).Scan(
		&cust.ID, &cust.BusinessID, &cust.Name, &cust.Phone, &cust.Email, &cust.ArchivedAt, &cust.CreatedAt, &cust.UpdatedAt, &cust.PreferredContact, &cust.InternalNotes,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create customer: %w", err)
	}

	return &cust, nil
}

// ListCustomers lists customers with optional search and pagination.
//
// SQL: SELECT * FROM customers WHERE business_id = $1 AND (archived_at IS NULL OR ...) AND ... LIMIT ... OFFSET ...
func (db *DB) ListCustomers(ctx context.Context, businessID string, search *string, includeArchived bool, limit int, offset int) ([]*Customer, error) {
	query := `
		SELECT id, business_id, name, phone, email, archived_at, created_at, updated_at, preferred_contact, internal_notes
		FROM customers
		WHERE business_id = $1
	`
	args := []interface{}{businessID}

	if !includeArchived {
		query += ` AND archived_at IS NULL`
	}

	if search != nil && *search != "" {
		query += ` AND (name ILIKE $` + fmt.Sprintf("%d", len(args)+1) + ` OR phone ILIKE $` + fmt.Sprintf("%d", len(args)+1) + ` OR email ILIKE $` + fmt.Sprintf("%d", len(args)+1) + `)`
		searchPattern := "%" + *search + "%"
		args = append(args, searchPattern)
	}

	query += ` ORDER BY updated_at DESC, id DESC LIMIT $` + fmt.Sprintf("%d", len(args)+1) + ` OFFSET $` + fmt.Sprintf("%d", len(args)+2)
	args = append(args, limit, offset)

	rows, err := db.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list customers: %w", err)
	}
	defer rows.Close()

	var customers []*Customer
	for rows.Next() {
		var cust Customer
		if err := rows.Scan(&cust.ID, &cust.BusinessID, &cust.Name, &cust.Phone, &cust.Email, &cust.ArchivedAt, &cust.CreatedAt, &cust.UpdatedAt, &cust.PreferredContact, &cust.InternalNotes); err != nil {
			return nil, fmt.Errorf("failed to scan customer: %w", err)
		}
		customers = append(customers, &cust)
	}

	return customers, rows.Err()
}

// GetCustomer retrieves a customer by ID.
//
// SQL: SELECT * FROM customers WHERE id = $1 AND business_id = $2
func (db *DB) GetCustomer(ctx context.Context, customerID, businessID string) (*Customer, error) {
	const query = `
		SELECT id, business_id, name, phone, email, archived_at, created_at, updated_at, preferred_contact, internal_notes
		FROM customers
		WHERE id = $1 AND business_id = $2
	`

	var cust Customer
	err := db.pool.QueryRow(ctx, query, customerID, businessID).Scan(
		&cust.ID, &cust.BusinessID, &cust.Name, &cust.Phone, &cust.Email, &cust.ArchivedAt, &cust.CreatedAt, &cust.UpdatedAt, &cust.PreferredContact, &cust.InternalNotes,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get customer: %w", err)
	}

	return &cust, nil
}

// UpdateCustomer updates customer details.
//
// SQL: UPDATE customers SET name = ..., phone = ..., email = ..., preferred_contact = ..., internal_notes = ..., updated_at = NOW() WHERE id = $1
func (db *DB) UpdateCustomer(ctx context.Context, customerID, businessID string, name *string, phone *string, email *string, preferredContact *string, internalNotes *string) (*Customer, error) {
	const query = `
		UPDATE customers
		SET name = COALESCE($1, name),
		    phone = COALESCE($2, phone),
		    email = COALESCE($3, email),
		    preferred_contact = COALESCE($4, preferred_contact),
		    internal_notes = COALESCE($5, internal_notes),
		    updated_at = NOW()
		WHERE id = $6 AND business_id = $7
		RETURNING id, business_id, name, phone, email, archived_at, created_at, updated_at, preferred_contact, internal_notes
	`

	var cust Customer
	err := db.pool.QueryRow(ctx, query, name, phone, email, preferredContact, internalNotes, customerID, businessID).Scan(
		&cust.ID, &cust.BusinessID, &cust.Name, &cust.Phone, &cust.Email, &cust.ArchivedAt, &cust.CreatedAt, &cust.UpdatedAt, &cust.PreferredContact, &cust.InternalNotes,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to update customer: %w", err)
	}

	return &cust, nil
}

// ArchiveCustomer archives a customer (soft delete).
//
// SQL: UPDATE customers SET archived_at = NOW() WHERE id = $1
func (db *DB) ArchiveCustomer(ctx context.Context, customerID, businessID string) error {
	const query = `UPDATE customers SET archived_at = NOW(), updated_at = NOW() WHERE id = $1 AND business_id = $2`
	_, err := db.pool.Exec(ctx, query, customerID, businessID)
	return err
}

// RestoreCustomer restores an archived customer.
//
// SQL: UPDATE customers SET archived_at = NULL WHERE id = $1
func (db *DB) RestoreCustomer(ctx context.Context, customerID, businessID string) error {
	const query = `UPDATE customers SET archived_at = NULL, updated_at = NOW() WHERE id = $1 AND business_id = $2`
	_, err := db.pool.Exec(ctx, query, customerID, businessID)
	return err
}

// Order represents an order record.
type Order struct {
	ID         string
	BusinessID string
	CustomerID string
	Status     string
	CreatedAt  string
	UpdatedAt  string
}

// CreateOrder creates a new order.
//
// SQL: INSERT INTO orders (business_id, customer_id, status, created_at, updated_at) VALUES (...)
func (db *DB) CreateOrder(ctx context.Context, businessID, customerID string) (*Order, error) {
	const query = `
		INSERT INTO orders (business_id, customer_id, status, created_at, updated_at)
		VALUES ($1, $2, 'pending', NOW(), NOW())
		RETURNING id, business_id, customer_id, status, created_at, updated_at
	`

	var order Order
	err := db.pool.QueryRow(ctx, query, businessID, customerID).Scan(
		&order.ID, &order.BusinessID, &order.CustomerID, &order.Status, &order.CreatedAt, &order.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create order: %w", err)
	}

	return &order, nil
}

// ListOrders lists orders.
//
// SQL: SELECT * FROM orders WHERE business_id = $1 ORDER BY created_at DESC
func (db *DB) ListOrders(ctx context.Context, businessID string, limit int, offset int) ([]*Order, error) {
	const query = `
		SELECT id, business_id, customer_id, status, created_at, updated_at
		FROM orders
		WHERE business_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := db.pool.Query(ctx, query, businessID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list orders: %w", err)
	}
	defer rows.Close()

	var orders []*Order
	for rows.Next() {
		var order Order
		if err := rows.Scan(&order.ID, &order.BusinessID, &order.CustomerID, &order.Status, &order.CreatedAt, &order.UpdatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan order: %w", err)
		}
		orders = append(orders, &order)
	}

	return orders, rows.Err()
}

// GetOrder retrieves an order by ID.
//
// SQL: SELECT * FROM orders WHERE id = $1 AND business_id = $2
func (db *DB) GetOrder(ctx context.Context, orderID, businessID string) (*Order, error) {
	const query = `
		SELECT id, business_id, customer_id, status, created_at, updated_at
		FROM orders
		WHERE id = $1 AND business_id = $2
	`

	var order Order
	err := db.pool.QueryRow(ctx, query, orderID, businessID).Scan(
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

// PurchaseItem represents a workroom purchase item.
type PurchaseItem struct {
	ID         string
	BusinessID string
	Name       string
	Quantity   int
	UnitPrice  float64
	Status     string
	CreatedAt  string
}

// CreatePurchaseItem creates a purchase item.
//
// SQL: INSERT INTO purchase_items (business_id, name, quantity, unit_price, status, created_at) VALUES (...)
func (db *DB) CreatePurchaseItem(ctx context.Context, businessID, name string, quantity int, unitPrice float64) (*PurchaseItem, error) {
	const query = `
		INSERT INTO purchase_items (business_id, name, quantity, unit_price, status, created_at)
		VALUES ($1, $2, $3, $4, 'pending', NOW())
		RETURNING id, business_id, name, quantity, unit_price, status, created_at
	`

	var item PurchaseItem
	err := db.pool.QueryRow(ctx, query, businessID, name, quantity, unitPrice).Scan(
		&item.ID, &item.BusinessID, &item.Name, &item.Quantity, &item.UnitPrice, &item.Status, &item.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create purchase item: %w", err)
	}

	return &item, nil
}

// ListPurchaseItems lists purchase items.
//
// SQL: SELECT * FROM purchase_items WHERE business_id = $1 ORDER BY created_at DESC
func (db *DB) ListPurchaseItems(ctx context.Context, businessID string, limit int, offset int) ([]*PurchaseItem, error) {
	const query = `
		SELECT id, business_id, name, quantity, unit_price, status, created_at
		FROM purchase_items
		WHERE business_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := db.pool.Query(ctx, query, businessID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list purchase items: %w", err)
	}
	defer rows.Close()

	var items []*PurchaseItem
	for rows.Next() {
		var item PurchaseItem
		if err := rows.Scan(&item.ID, &item.BusinessID, &item.Name, &item.Quantity, &item.UnitPrice, &item.Status, &item.CreatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan purchase item: %w", err)
		}
		items = append(items, &item)
	}

	return items, rows.Err()
}

// GetPurchaseItem retrieves a purchase item.
//
// SQL: SELECT * FROM purchase_items WHERE id = $1 AND business_id = $2
func (db *DB) GetPurchaseItem(ctx context.Context, itemID, businessID string) (*PurchaseItem, error) {
	const query = `
		SELECT id, business_id, name, quantity, unit_price, status, created_at
		FROM purchase_items
		WHERE id = $1 AND business_id = $2
	`

	var item PurchaseItem
	err := db.pool.QueryRow(ctx, query, itemID, businessID).Scan(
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

// UpdatePurchaseItem updates a purchase item.
//
// SQL: UPDATE purchase_items SET name = ..., quantity = ..., unit_price = ... WHERE id = $1
func (db *DB) UpdatePurchaseItem(ctx context.Context, itemID, businessID, name string, quantity int, unitPrice float64) (*PurchaseItem, error) {
	const query = `
		UPDATE purchase_items
		SET name = $1, quantity = $2, unit_price = $3
		WHERE id = $4 AND business_id = $5
		RETURNING id, business_id, name, quantity, unit_price, status, created_at
	`

	var item PurchaseItem
	err := db.pool.QueryRow(ctx, query, name, quantity, unitPrice, itemID, businessID).Scan(
		&item.ID, &item.BusinessID, &item.Name, &item.Quantity, &item.UnitPrice, &item.Status, &item.CreatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to update purchase item: %w", err)
	}

	return &item, nil
}

// DeletePurchaseItem deletes a purchase item.
//
// SQL: DELETE FROM purchase_items WHERE id = $1 AND business_id = $2
func (db *DB) DeletePurchaseItem(ctx context.Context, itemID, businessID string) error {
	const query = `DELETE FROM purchase_items WHERE id = $1 AND business_id = $2`
	_, err := db.pool.Exec(ctx, query, itemID, businessID)
	return err
}

// GetUserBusinessID retrieves the first business ID for a user.
//
// SQL: SELECT business_id FROM business_memberships WHERE user_id = $1 LIMIT 1
func (db *DB) GetUserBusinessID(ctx context.Context, userID string) (string, error) {
	const query = `
		SELECT business_id
		FROM business_memberships
		WHERE user_id = $1
		LIMIT 1
	`

	var businessID string
	err := db.pool.QueryRow(ctx, query, userID).Scan(&businessID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", nil
		}
		return "", fmt.Errorf("failed to get user business id: %w", err)
	}

	return businessID, nil
}

// CreateCustomerEvent creates an audit event for a customer.
//
// SQL: INSERT INTO customer_events (business_id, customer_id, actor_id, event_type, metadata)
//
//	VALUES ($1, $2, $3, $4, $5) RETURNING id, created_at
func (db *DB) CreateCustomerEvent(ctx context.Context, businessID, customerID, actorID, eventType, metadata string) (string, error) {
	const query = `
		INSERT INTO customer_events (business_id, customer_id, actor_id, event_type, metadata)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at
	`

	var eventID string
	var createdAt string
	err := db.pool.QueryRow(ctx, query, businessID, customerID, actorID, eventType, metadata).Scan(&eventID, &createdAt)
	if err != nil {
		return "", fmt.Errorf("failed to create customer event: %w", err)
	}

	return eventID, nil
}
