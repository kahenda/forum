package filters

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/kahenda/forum/internal/auth"
	"github.com/kahenda/forum/internal/database"
	"github.com/kahenda/forum/internal/posts"
)

func templatesReachable() bool {
	_, err := os.Stat("web/templates/base.html")
	return err == nil
}

func setupTestDB(t *testing.T) *sql.DB {
	t.Helper()
	if !templatesReachable() {
		t.Skip("web/templates not reachable from this package's test working directory; skipping")
	}
	path := t.TempDir() + "/test.db"
	db, err := database.Connect(path)
	if err != nil {
		t.Fatalf("failed to connect test db: %v", err)
	}
	if err := database.Migrate(db); err != nil {
		t.Fatalf("failed to run migrations: %v", err)
	}
	return db
}

func createTestUser(t *testing.T, db *sql.DB, email, username string) int64 {
	t.Helper()
	res, err := db.Exec(
		`INSERT INTO users (email, username, password_hash) VALUES (?, ?, ?)`,
		email, username, "hash",
	)
	if err != nil {
		t.Fatalf("failed to create test user: %v", err)
	}
	id, _ := res.LastInsertId()
	return id
}

func requestAs(t *testing.T, db *sql.DB, userID int64, url string) *http.Request {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, url, nil)

	if userID > 0 {
		token, err := auth.CreateSession(db, userID)
		if err != nil {
			t.Fatalf("failed to create session: %v", err)
		}
		req.AddCookie(&http.Cookie{Name: auth.CookieName, Value: token})
	}

	return req
}

func TestHandleFiltersAll(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	userID := createTestUser(t, db, "author@example.com", "author")
	if _, err := db.Exec(
		`INSERT INTO posts (user_id, title, content) VALUES (?, ?, ?)`,
		userID, "Test Post", "content",
	); err != nil {
		t.Fatalf("failed to create test post: %v", err)
	}

	repo := posts.NewPostRepository(db)
	h := NewHandler(repo, db)

	req := requestAs(t, db, 0, "/filters?filter=all")
	w := httptest.NewRecorder()

	handler := auth.OptionalAuth(db, http.HandlerFunc(h.HandleFilters))
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Test Post") {
		t.Error("expected 'all' filter to include the test post")
	}
}

func TestHandleFiltersByCategory(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	userID := createTestUser(t, db, "author2@example.com", "author2")
	res, err := db.Exec(
		`INSERT INTO posts (user_id, title, content) VALUES (?, ?, ?)`,
		userID, "Tech Post", "content",
	)
	if err != nil {
		t.Fatalf("failed to create test post: %v", err)
	}
	postID, _ := res.LastInsertId()

	if _, err := db.Exec(
		`INSERT INTO post_categories (post_id, category_id) VALUES (?, 2)`, postID,
	); err != nil {
		t.Fatalf("failed to attach category: %v", err)
	}

	repo := posts.NewPostRepository(db)
	h := NewHandler(repo, db)

	req := requestAs(t, db, 0, "/filters?filter=category:2")
	w := httptest.NewRecorder()

	handler := auth.OptionalAuth(db, http.HandlerFunc(h.HandleFilters))
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Tech Post") {
		t.Error("expected category filter to include the tech post")
	}
}

func TestHandleFiltersMyPostsRequiresAuth(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := posts.NewPostRepository(db)
	h := NewHandler(repo, db)

	req := requestAs(t, db, 0, "/filters?filter=my-posts")
	w := httptest.NewRecorder()

	handler := auth.OptionalAuth(db, http.HandlerFunc(h.HandleFilters))
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusForbidden {
		t.Errorf("expected 403 when not logged in, got %d", w.Code)
	}
}

func TestHandleFiltersMyPosts(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	userID := createTestUser(t, db, "myposts@example.com", "mypostsuser")
	if _, err := db.Exec(
		`INSERT INTO posts (user_id, title, content) VALUES (?, ?, ?)`,
		userID, "My Own Post", "content",
	); err != nil {
		t.Fatalf("failed to create test post: %v", err)
	}

	repo := posts.NewPostRepository(db)
	h := NewHandler(repo, db)

	req := requestAs(t, db, userID, "/filters?filter=my-posts")
	w := httptest.NewRecorder()

	handler := auth.OptionalAuth(db, http.HandlerFunc(h.HandleFilters))
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "My Own Post") {
		t.Error("expected my-posts filter to include the user's own post")
	}
}

func TestHandleFiltersLiked(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	authorID := createTestUser(t, db, "author3@example.com", "author3")
	likerID := createTestUser(t, db, "liker@example.com", "liker")

	res, err := db.Exec(
		`INSERT INTO posts (user_id, title, content) VALUES (?, ?, ?)`,
		authorID, "Liked Post", "content",
	)
	if err != nil {
		t.Fatalf("failed to create test post: %v", err)
	}
	postID, _ := res.LastInsertId()

	if _, err := db.Exec(
		`INSERT INTO reactions (user_id, target_type, target_id, value) VALUES (?, 'post', ?, 1)`,
		likerID, postID,
	); err != nil {
		t.Fatalf("failed to create reaction: %v", err)
	}

	repo := posts.NewPostRepository(db)
	h := NewHandler(repo, db)

	req := requestAs(t, db, likerID, "/filters?filter=liked")
	w := httptest.NewRecorder()

	handler := auth.OptionalAuth(db, http.HandlerFunc(h.HandleFilters))
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Liked Post") {
		t.Error("expected liked filter to include the post the user liked")
	}
}

func TestHandleFiltersInvalidCategory(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := posts.NewPostRepository(db)
	h := NewHandler(repo, db)

	req := requestAs(t, db, 0, "/filters?filter=category:notanumber")
	w := httptest.NewRecorder()

	handler := auth.OptionalAuth(db, http.HandlerFunc(h.HandleFilters))
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for invalid category, got %d", w.Code)
	}
}
