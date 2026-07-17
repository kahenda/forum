package reactions_test

import (
	"database/sql"
	"testing"

	"github.com/kahenda/forum/internal/models"   
	"github.com/kahenda/forum/internal/reactions"

	_ "github.com/mattn/go-sqlite3"
)


func TestToggleReactionStates(t *testing.T) {
	// Setup localized in-memory test database for reactions
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("failed to open DB: %v", err)
	}
	defer db.Close()

	schema := `
	CREATE TABLE reactions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER,
		target_type TEXT,
		target_id INTEGER,
		type INTEGER,
		UNIQUE(user_id, target_type, target_id)
	);
	`
	if _, err := db.Exec(schema); err != nil {
		t.Fatalf("failed to create schema: %v", err)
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

	likes, _, _ := repo.GetCounts(targetType, targetID)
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

	likes, _, _ = repo.GetCounts(targetType, targetID)
	if err != nil {
		t.Fatalf("failed getting counts: %v", err)
	}
	if likes != 0 {
		t.Errorf("expected reaction to toggle off down to 0, got %d", likes)
	}

	// State 3: Re-insert a Like, then click Dislike -> Expect UPDATE (Switch state)
	if err := repo.ToggleReaction(userID, targetType, targetID, models.Like); err != nil {
		t.Fatalf("failed re-insert like: %v",err)
	} 

	err = repo.ToggleReaction(userID, targetType, targetID, models.Dislike) // switch to dislike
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