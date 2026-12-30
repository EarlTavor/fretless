// Package sqlite provides pure-Go SQLite connection management, embedded migrations, and repositories.
package sqlite

import (
	"context"
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite" // Register pure-Go SQLite driver.
)

// DB wraps the single-writer SQLite database handle.
type DB struct {
	sqlDB *sql.DB
}

// Open opens a SQLite database at dbPath configured for desktop WAL durability.
func Open(ctx context.Context, dbPath string) (*DB, error) {
	sqlDB, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open sqlite database: %w", err)
	}
	sqlDB.SetMaxOpenConns(1)

	pragmas := []string{
		"PRAGMA journal_mode = WAL;",
		"PRAGMA busy_timeout = 5000;",
		"PRAGMA foreign_keys = ON;",
	}
	for _, stmt := range pragmas {
		if _, err := sqlDB.ExecContext(ctx, stmt); err != nil {
			_ = sqlDB.Close()
			return nil, fmt.Errorf("apply sqlite pragma %q: %w", stmt, err)
		}
	}

	return &DB{sqlDB: sqlDB}, nil
}

// SQL exposes the underlying *sql.DB handle for repositories and tests.
func (d *DB) SQL() *sql.DB {
	return d.sqlDB
}

// Close closes the underlying SQLite connection handle.
func (d *DB) Close() error {
	if d == nil || d.sqlDB == nil {
		return nil
	}

	return d.sqlDB.Close()
}
