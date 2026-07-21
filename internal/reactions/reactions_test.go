package reactions_test

import (
	"database/sql"
	"testing"

	"github.com/kahenda/forum/internal/database"
	"github.com/kahenda/forum/internal/models"
	"github.com/kahenda/forum/internal/reactions"

	_ "github.com/mattn/go-sqlite3"
)

func TestToggleReactionStates(t *testing.T) {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("failed to open DB: %v", err)
	}
	defer db.Close()

	// Run the real schema so this test can never drift out of sync
	// with migrations.sql.
	if err := database.Migrate(db); err != nil {
		t.Fatalf("failed to run migrations: %v", err)
	}

	repo := reactions.NewRepository(db)

	userID := 10
	targetID := 99
	targetType := "post"

	// State 1: Fresh reaction -> Expect clean INSERT of a Like (1)
	err = repo.ToggleReaction(userID, targetType, targetID, models.Like)
	if err != nil {
		t.Fatalf("failed baseline insert: %v", err)
	}

	likes, _, err := repo.GetCounts(targetType, targetID)
	if err != nil {
		t.Fatalf("failed getting counts: %v", err)
	}
	if likes != 1 {
		t.Errorf("expected 1 like, got %d", likes)
	}

	// State 2: Click the same reaction again -> Expect DELETE (Toggle off)
	err = repo.ToggleReaction(userID, targetType, targetID, models.Like)
	if err != nil {
		t.Fatalf("failed toggle off: %v", err)
	}

	likes, _, err = repo.GetCounts(targetType, targetID)
	if err != nil {
		t.Fatalf("failed getting counts: %v", err)
	}
	if likes != 0 {
		t.Errorf("expected reaction to toggle off down to 0, got %d", likes)
	}

	// State 3: Re-insert a Like, then click Dislike -> Expect UPDATE (Switch state)
	if err := repo.ToggleReaction(userID, targetType, targetID, models.Like); err != nil {
		t.Fatalf("failed re-insert like: %v", err)
	}
	err = repo.ToggleReaction(userID, targetType, targetID, models.Dislike)
	if err != nil {
		t.Fatalf("failed vote switch: %v", err)
	}

	likes, dislikes, err := repo.GetCounts(targetType, targetID)
	if err != nil {
		t.Fatalf("failed getting counts: %v", err)
	}
	if likes != 0 || dislikes != 1 {
		t.Errorf("expected vote to flip entirely to 0 likes and 1 dislike. Got likes: %d, dislikes: %d", likes, dislikes)
	}
}
