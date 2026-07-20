package config

import (
	"os"
	"testing"
)

func TestLoadDefaults(t *testing.T) {
	os.Unsetenv("PORT")
	os.Unsetenv("DB_PATH")

	cfg := Load()

	if cfg.Port != "8080" {
		t.Errorf("expected default port 8080, got %s", cfg.Port)
	}
	if cfg.DBPath != "./data/forum.db" {
		t.Errorf("expected default db path ./data/forum.db, got %s", cfg.DBPath)
	}
}

func TestLoadFromEnv(t *testing.T) {
	os.Setenv("PORT", "9090")
	os.Setenv("DB_PATH", "/tmp/custom.db")
	defer os.Unsetenv("PORT")
	defer os.Unsetenv("DB_PATH")

	cfg := Load()

	if cfg.Port != "9090" {
		t.Errorf("expected port 9090 from env, got %s", cfg.Port)
	}
	if cfg.DBPath != "/tmp/custom.db" {
		t.Errorf("expected db path /tmp/custom.db from env, got %s", cfg.DBPath)
	}
}
