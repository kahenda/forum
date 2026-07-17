package comments

import (
	"database/sql"
	"testing"

	"github.com/kahenda/forum/internal/models"

	_ "github.com/mattn/go-sqlite3" // Ensure your sqlite driver is imported
)

func setupTestDB(t *testing.T) *sql.DB {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("failed to open in-memory database: %v", err)
	}

	// Create bare minimum schema needed for testing comments
	schema := `
	CREATE TABLE users (id INTEGER PRIMARY KEY, username TEXT);
	CREATE TABLE comments (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		post_id INTEGER,
		user_id INTEGER,
		content TEXT,
		created_at DATETIME
	);
	INSERT INTO users (id, username) VALUES (1, 'Ochieng');
	`
	if _, err := db.Exec(schema); err != nil {
		t.Fatalf("failed to seed test schema: %v", err)
	}
	return db
}

func TestCommentLifecycle(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := NewRepository(db)

	// Test 1: Creating a comment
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

	// Test 2: Retrieving comments by Post ID (tests the SQL JOIN logic)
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

	// Verifies the JOIN statement successfully pulled the username
	if commentsList[0].AuthorName != "Ochieng" {
		t.Errorf("expected AuthorName to be 'Ochieng', got '%s'", commentsList[0].AuthorName)
	}
}