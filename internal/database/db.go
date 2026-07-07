package database

import (
	"database/sql"
	_ "embed"
	"os"
	"path/filepath"

	_ "github.com/mattn/go-sqlite3"
)

//go:embed migrations.sql
var migrationsSQL string

// Connect opens (or creates) the SQLite database file at path.
func Connect(path string) (*sql.DB, error) {
	if dir := filepath.Dir(path); dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, err
		}
	}

	db, err := sql.Open("sqlite3", path+"?_foreign_keys=on")
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	return db, nil
}

// Migrate runs the schema in migrations.sql. Safe to call on every startup
// since all statements use IF NOT EXISTS / INSERT OR IGNORE.
func Migrate(db *sql.DB) error {
	_, err := db.Exec(migrationsSQL)
	return err
}
