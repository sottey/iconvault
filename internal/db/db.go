package db

import (
	"database/sql"
	"fmt"

	_ "github.com/mattn/go-sqlite3"
)

// Connect opens (or creates) the SQLite DB at given path.
func Connect(dbPath string) (*sql.DB, error) {
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("cannot open DB: %w", err)
	}
	// Test connection
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("cannot ping DB: %w", err)
	}
	return db, nil
}

// InitSchema ensures the 'icons' table exists.
func InitSchema(db *sql.DB) error {
	schema := `
	CREATE TABLE IF NOT EXISTS icons (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		path TEXT NOT NULL,
		filename TEXT NOT NULL,
		extension TEXT NOT NULL,
		tags TEXT,
		description TEXT
	);
	`
	_, err := db.Exec(schema)
	if err != nil {
		return fmt.Errorf("failed to create schema: %w", err)
	}
	return nil
}
