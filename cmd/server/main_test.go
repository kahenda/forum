package main

import (
	"testing"

	"github.com/kahenda/forum/internal/config"
	"github.com/kahenda/forum/internal/database"
)

// TestServerStartupSequence verifies the same steps main() performs on
// startup — loading config and connecting + migrating the database —
// succeed together. main() itself isn't called directly since it blocks
// forever on ListenAndServe and calls log.Fatalf on error, which would
// kill the test process rather than fail gracefully.
func TestServerStartupSequence(t *testing.T) {
	t.Setenv("DB_PATH", t.TempDir()+"/startup_test.db")

	cfg := config.Load()
	if cfg.DBPath == "" {
		t.Fatal("expected DBPath to be set from config")
	}

	db, err := database.Connect(cfg.DBPath)
	if err != nil {
		t.Fatalf("database.Connect failed: %v", err)
	}
	defer db.Close()

	if err := database.Migrate(db); err != nil {
		t.Fatalf("database.Migrate failed: %v", err)
	}

	var count int
	if err := db.QueryRow(`SELECT COUNT(1) FROM categories`).Scan(&count); err != nil {
		t.Fatalf("failed to query seeded categories after startup sequence: %v", err)
	}
	if count == 0 {
		t.Error("expected seeded categories to exist after a fresh startup sequence")
	}
}
