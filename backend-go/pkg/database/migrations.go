package database

import (
	"context"
	"embed"
	"fmt"
	"log"
	"sort"
	"strings"
)

// migrationFS embeds all SQL migration files from the migrations directory.
//
//go:embed migrations/*.sql
var migrationFS embed.FS

// Migration represents a single database migration file.
type Migration struct {
	name    string
	content string
}

// RunMigrations executes all pending database migrations.
func (db *DB) RunMigrations(ctx context.Context) error {
	entries, err := migrationFS.ReadDir("migrations")
	if err != nil {
		return fmt.Errorf("failed to read migration directory: %w", err)
	}

	var migrations []Migration
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".sql") {
			content, err := migrationFS.ReadFile(fmt.Sprintf("migrations/%s", entry.Name()))
			if err != nil {
				return fmt.Errorf("failed to read migration file %s: %w", entry.Name(), err)
			}
			migrations = append(migrations, Migration{
				name:    entry.Name(),
				content: string(content),
			})
		}
	}

	sort.Slice(migrations, func(i, j int) bool {
		return migrations[i].name < migrations[j].name
	})

	// Execute each migration
	for _, migration := range migrations {
		// Split statements by breakpoint comment
		statements := strings.Split(migration.content, "--> statement-breakpoint")

		for _, stmt := range statements {
			stmt = strings.TrimSpace(stmt)
			if stmt == "" {
				continue
			}

			// Execute each statement individually
			if _, err := db.pool.Exec(ctx, stmt); err != nil {
				errMsg := err.Error()
				// Skip errors for objects that already exist
				if strings.Contains(errMsg, "already exists") || strings.Contains(errMsg, "SQLSTATE 42710") || strings.Contains(errMsg, "duplicate key") {
					log.Printf("⚠️  Skipping existing object in %s: %v", migration.name, err)
					continue
				}
				return fmt.Errorf("failed to execute migration %s: %w\nSQL: %s", migration.name, err, stmt)
			}
		}

		log.Printf("✅ Successfully executed migration: %s", migration.name)
	}

	return nil
}
