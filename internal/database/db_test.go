package database

import (
	"os"
	"testing"
)

func TestConnectAndMigrate(t *testing.T) {
	path := t.TempDir() + "/test.db"

	db, err := Connect(path)
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer db.Close()
	defer os.Remove(path)

	if err := Migrate(db); err != nil {
		t.Fatalf("Migrate failed: %v", err)
	}

	tables := []string{"users", "sessions", "categories", "posts", "post_categories", "comments", "reactions"}
	for _, table := range tables {
		var name string
		err := db.QueryRow(`SELECT name FROM sqlite_master WHERE type='table' AND name=?`, table).Scan(&name)
		if err != nil {
			t.Errorf("expected table %q to exist, got error: %v", table, err)
		}
	}
}

func TestConnectCreatesParentDir(t *testing.T) {
	path := t.TempDir() + "/nested/dir/test.db"

	db, err := Connect(path)
	if err != nil {
		t.Fatalf("Connect failed to create nested directory: %v", err)
	}
	defer db.Close()

	if _, err := os.Stat(path); err != nil {
		t.Errorf("expected db file to exist at %s: %v", path, err)
	}
}

func TestSeededCategoriesExist(t *testing.T) {
	path := t.TempDir() + "/test.db"

	db, err := Connect(path)
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer db.Close()

	if err := Migrate(db); err != nil {
		t.Fatalf("Migrate failed: %v", err)
	}

	var count int
	if err := db.QueryRow(`SELECT COUNT(1) FROM categories`).Scan(&count); err != nil {
		t.Fatalf("failed to count categories: %v", err)
	}
	if count == 0 {
		t.Error("expected seeded categories to exist, found none")
	}
}
