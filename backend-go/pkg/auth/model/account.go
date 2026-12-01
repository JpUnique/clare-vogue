package model

import "time"

// Account is a row of auth_account_profiles.
type Account struct {
	UserID       string
	Username     string
	Email        string
	PasswordHash string
	FullName     string
	Phone        string
	CreatedAt    time.Time
}

// NewAccount carries the values needed to insert an account.
type NewAccount struct {
	UserID       string
	Username     string
	Email        string
	FullName     string
	Phone        string
	PasswordHash string
}

// PasswordResetToken is a stored reset token; ExpiresAt is in Unix milliseconds.
type PasswordResetToken struct {
	UserID    string
	ExpiresAt int64
}
