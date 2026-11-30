package repository

import (
	"context"

	"github.com/jpunique/clare-vogue/backend/pkg/database"
)

// Repository checks the availability of backing stores.
type Repository interface {
	PingDatabase(ctx context.Context) error
}

type postgres struct {
	db *database.DB
}

func New(db *database.DB) Repository {
	return &postgres{db: db}
}

func (r *postgres) PingDatabase(ctx context.Context) error {
	return r.db.Health(ctx)
}
