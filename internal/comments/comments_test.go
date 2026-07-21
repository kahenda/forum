package comments

import (
	"database/sql"
	"testing"

	"github.com/kahenda/forum/internal/database"
	"github.com/kahenda/forum/internal/models"

	_ "github.com/mattn/go-sqlite3"
)

func setupTestDB(t *testing.T) *sql.DB {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("failed to open in-memory database: %v", err)
	}

	// Run the real schema so this test can never drift out of sync
	// with migrations.sql.
	if err := database.Migrate(db); err != nil {
		t.Fatalf("failed to run migrations: %v", err)
	}

	if _, err := db.Exec(`INSERT INTO users (id, username, email, password_hash) VALUES (1, 'Ochieng', 'ochieng@example.com', 'hash')`); err != nil {
		t.Fatalf("failed to seed test user: %v", err)
	}

	return db
}

func TestCommentLifecycle(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := NewRepository(db)

	newComment := &models.Comment{
		PostID:  42,
		UserID:  1,
		Content: "This is a clean unit test comment!",
	}

	err := repo.Create(newComment)
	if err != nil {
		t.Errorf("expected no error during creation, got: %v", err)
	}

	if newComment.ID == 0 {
		t.Error("expected comment ID to be populated by LastInsertId, got 0")
	}

	commentsList, err := repo.GetByPostID(42)
	if err != nil {
		t.Errorf("expected no error during fetch, got: %v", err)
	}

	if len(commentsList) != 1 {
		t.Fatalf("expected 1 comment, found %d", len(commentsList))
	}

	if commentsList[0].Content != "This is a clean unit test comment!" {
		t.Errorf("content mismatch: got %s", commentsList[0].Content)
	}

	if commentsList[0].AuthorName != "Ochieng" {
		t.Errorf("expected AuthorName to be 'Ochieng', got '%s'", commentsList[0].AuthorName)
	}

	if commentsList[0].Likes != 0 || commentsList[0].Dislikes != 0 {
		t.Errorf("expected 0 likes/dislikes on a fresh comment, got %d/%d", commentsList[0].Likes, commentsList[0].Dislikes)
	}
}
