package sqlite

import (
	"database/sql"
	"fmt"
	"iam/apperrors"

	_ "github.com/mattn/go-sqlite3"
)

func Connect(databaseDSN string) (*sql.DB, error) {
	db, err := sql.Open("sqlite3", databaseDSN)

	if err != nil {
		return nil, fmt.Errorf("%w: opening database: %w", apperrors.ErrDBConnection, err)
	}

	if err := IntializeSchema(db); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("%w: initializing database: %w", apperrors.ErrDBConnection, err)
	}

	return db, nil
}

func IntializeSchema(db *sql.DB) error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS tenants (
            id TEXT NOT NULL PRIMARY KEY,
            name TEXT NOT NULL UNIQUE,
            description TEXT NOT NULL,
            createdAt TEXT NOT NULL
        )`,

		`CREATE INDEX IF NOT EXISTS idx_tenants_created_at_id
        ON tenants(createdAt DESC, id DESC)`,
	}

	for _, query := range queries {
		if _, err := db.Exec(query); err != nil {
			return fmt.Errorf("initializing database schema: %w", err)
		}
	}

	return nil
}
