package db

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

// DB wraps a SQLite connection.
type DB struct {
	db *sql.DB
}

// User represents an authenticated user stored in SQLite.
type User struct {
	ID        int64
	Login     string
	Name      string
	CreatedAt int64
}

// Open opens (or creates) the SQLite database at path.
// WAL mode and foreign key enforcement are configured at open time via DSN.
// The parent directory is created if it does not exist.
func Open(path string) (*DB, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return nil, fmt.Errorf("db.Open: mkdir %s: %w", filepath.Dir(path), err)
	}

	dsn := fmt.Sprintf("file:%s?_pragma=journal_mode%%3DWAL&_pragma=foreign_keys%%3DON", path)
	sqlDB, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("db.Open: sql.Open %s: %w", path, err)
	}

	// Single connection — pragma enforcement is per-connection; avoid pool complications.
	sqlDB.SetMaxOpenConns(1)

	// Verify WAL mode was actually applied (it's a no-op if file exists in another mode).
	var mode string
	if err := sqlDB.QueryRow("PRAGMA journal_mode").Scan(&mode); err != nil {
		sqlDB.Close()
		return nil, fmt.Errorf("db.Open: check journal_mode: %w", err)
	}
	if mode == "wal" {
		log.Printf("db: WAL mode confirmed")
	} else {
		log.Printf("db: WARN: WAL not applied, mode=%s", mode)
	}

	if err := applySchema(sqlDB); err != nil {
		sqlDB.Close()
		return nil, fmt.Errorf("db.Open: applySchema: %w", err)
	}

	return &DB{db: sqlDB}, nil
}

// Close releases the underlying database connection.
func (d *DB) Close() error {
	return d.db.Close()
}
