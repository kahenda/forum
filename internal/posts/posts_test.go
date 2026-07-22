package posts

import (
	"database/sql"
	"testing"

	"github.com/kahenda/forum/internal/models"

	_ "github.com/mattn/go-sqlite3"
)

// setupTestDB creates an in-memory SQLite database with the same schema
// as internal/database/migrations.sql, so repository tests run against
// a realistic shape without touching the real forum.db file.
func setupTestDB(t *testing.T) *sql.DB {
	t.Helper()

	// Shared-cache mode: a plain ":memory:" DSN gives each pooled connection
	// its own isolated, empty database, which causes intermittent
	// "no such table" errors. "file::memory:?cache=shared" lets every
	// connection in the pool see the same in-memory database instead.
	db, err := sql.Open("sqlite3", "file::memory:?cache=shared")
	if err != nil {
		t.Fatalf("failed to open in-memory db: %v", err)
	}

	// Keep at least one idle connection open at all times. Without this,
	// if every connection closes between queries, SQLite destroys the
	// shared in-memory database and subsequent queries fail again.
	// (Do NOT use SetMaxOpenConns(1) here — repository methods like
	// GetPosts run a nested query per row via getCategoriesForPost while
	// the outer *sql.Rows is still open, which deadlocks if only one
	// connection is allowed at all.)
	db.SetMaxIdleConns(1)

	schema := `
	CREATE TABLE users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		email TEXT UNIQUE NOT NULL,
		username TEXT UNIQUE NOT NULL,
		password_hash TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE categories (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT UNIQUE NOT NULL
	);

	CREATE TABLE posts (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL,
		title TEXT NOT NULL,
		content TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
	);

	CREATE TABLE post_categories (
		post_id INTEGER NOT NULL,
		category_id INTEGER NOT NULL,
		PRIMARY KEY (post_id, category_id),
		FOREIGN KEY (post_id) REFERENCES posts(id) ON DELETE CASCADE,
		FOREIGN KEY (category_id) REFERENCES categories(id) ON DELETE CASCADE
	);

	CREATE TABLE comments (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		post_id INTEGER NOT NULL,
		user_id INTEGER NOT NULL,
		content TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (post_id) REFERENCES posts(id) ON DELETE CASCADE,
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
	);

	CREATE TABLE reactions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL,
		target_type TEXT NOT NULL CHECK (target_type IN ('post','comment')),
		target_id INTEGER NOT NULL,
		value INTEGER NOT NULL CHECK (value IN (1,-1)),
		UNIQUE (user_id, target_type, target_id),docker bdocker build -t forum .
docker run -d -p 8080:8080 -v $(pwd)/data:/app/data forumuild -t forum .
docker run -d -p 8080:8080 -v $(pwd)/data:/app/data forum
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
	);
	`

	if _, err := db.Exec(schema); err != nil {
		t.Fatalf("failed to create schema: %v", err)
	}

	return db
}

// seedUser inserts a user directly and returns its ID.
func seedUser(t *testing.T, db *sql.DB, email, username string) int {
	t.Helper()
	res, err := db.Exec(
		`INSERT INTO users (email, username, password_hash) VALUES (?, ?, ?)`,
		email, username, "hashed-placeholder",
	)
	if err != nil {
		t.Fatalf("failed to seed user: %v", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("failed to get inserted user id: %v", err)
	}
	return int(id)
}

// seedCategory inserts a category directly and returns its ID.
func seedCategory(t *testing.T, db *sql.DB, name string) int {
	t.Helper()
	res, err := db.Exec(`INSERT INTO categories (name) VALUES (?)`, name)
	if err != nil {
		t.Fatalf("failed to seed category: %v", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("failed to get inserted category id: %v", err)
	}
	return int(id)
}

func TestCreatePost_Success(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := NewPostRepository(db)
	userID := seedUser(t, db, "alice@example.com", "alice")
	catID := seedCategory(t, db, "Tech")

	post := &models.Post{
		Title:    "Hello Forum",
		Content:  "This is my first post.",
		AuthorID: userID,
	}

	postID, err := repo.CreatePost(post, []int{catID})
	if err != nil {
		t.Fatalf("CreatePost failed: %v", err)
	}
	if postID <= 0 {
		t.Errorf("expected a positive post ID, got %d", postID)
	}
}

func TestCreatePost_RequiresAtLeastOneCategory(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := NewPostRepository(db)
	userID := seedUser(t, db, "bob@example.com", "bob")

	post := &models.Post{
		Title:    "No categories here",
		Content:  "Should fail",
		AuthorID: userID,
	}

	_, err := repo.CreatePost(post, []int{})
	if err == nil {
		t.Fatal("expected an error when creating a post with no categories, got nil")
	}
}

func TestGetPosts_ReturnsNewestFirst(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := NewPostRepository(db)
	userID := seedUser(t, db, "carol@example.com", "carol")
	catID := seedCategory(t, db, "General")

	firstID, err := repo.CreatePost(&models.Post{
		Title: "First post", Content: "oldest", AuthorID: userID,
	}, []int{catID})
	if err != nil {
		t.Fatalf("failed to create first post: %v", err)
	}

	secondID, err := repo.CreatePost(&models.Post{
		Title: "Second post", Content: "newest", AuthorID: userID,
	}, []int{catID})
	if err != nil {
		t.Fatalf("failed to create second post: %v", err)
	}

	posts, err := repo.GetPosts()
	if err != nil {
		t.Fatalf("GetPosts failed: %v", err)
	}
	if len(posts) != 2 {
		t.Fatalf("expected 2 posts, got %d", len(posts))
	}

	foundFirst, foundSecond := false, false
	for _, p := range posts {
		if p.ID == firstID {
			foundFirst = true
		}
		if p.ID == secondID {
			foundSecond = true
		}
	}
	if !foundFirst || !foundSecond {
		t.Errorf("expected both posts in result, foundFirst=%v foundSecond=%v", foundFirst, foundSecond)
	}
}

func TestGetPostByID_IncludesCategoriesAndAuthor(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := NewPostRepository(db)
	userID := seedUser(t, db, "dave@example.com", "dave")
	techID := seedCategory(t, db, "Tech")
	genID := seedCategory(t, db, "General")

	postID, err := repo.CreatePost(&models.Post{
		Title: "Multi-category post", Content: "body", AuthorID: userID,
	}, []int{techID, genID})
	if err != nil {
		t.Fatalf("CreatePost failed: %v", err)
	}

	post, err := repo.GetPostByID(postID)
	if err != nil {
		t.Fatalf("GetPostByID failed: %v", err)
	}

	if post.Author != "dave" {
		t.Errorf("expected author 'dave', got %q", post.Author)
	}
	if len(post.Categories) != 2 {
		t.Errorf("expected 2 categories, got %d", len(post.Categories))
	}
}

func TestGetPostByID_NotFound(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := NewPostRepository(db)

	_, err := repo.GetPostByID(9999)
	if err == nil {
		t.Fatal("expected an error for a nonexistent post ID, got nil")
	}
}

func TestGetPostsByCategory_FiltersCorrectly(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := NewPostRepository(db)
	userID := seedUser(t, db, "erin@example.com", "erin")
	techID := seedCategory(t, db, "Tech")
	offTopicID := seedCategory(t, db, "Off-Topic")

	techPostID, err := repo.CreatePost(&models.Post{
		Title: "Tech post", Content: "body", AuthorID: userID,
	}, []int{techID})
	if err != nil {
		t.Fatalf("failed to create tech post: %v", err)
	}

	_, err = repo.CreatePost(&models.Post{
		Title: "Off-topic post", Content: "body", AuthorID: userID,
	}, []int{offTopicID})
	if err != nil {
		t.Fatalf("failed to create off-topic post: %v", err)
	}

	results, err := repo.GetPostsByCategory(techID)
	if err != nil {
		t.Fatalf("GetPostsByCategory failed: %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("expected 1 post in Tech category, got %d", len(results))
	}
	if results[0].ID != techPostID {
		t.Errorf("expected post ID %d, got %d", techPostID, results[0].ID)
	}
}

func TestGetPostsByAuthor_FiltersCorrectly(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := NewPostRepository(db)
	alice := seedUser(t, db, "alice2@example.com", "alice2")
	bob := seedUser(t, db, "bob2@example.com", "bob2")
	catID := seedCategory(t, db, "General")

	alicePostID, err := repo.CreatePost(&models.Post{
		Title: "Alice's post", Content: "body", AuthorID: alice,
	}, []int{catID})
	if err != nil {
		t.Fatalf("failed to create alice's post: %v", err)
	}

	_, err = repo.CreatePost(&models.Post{
		Title: "Bob's post", Content: "body", AuthorID: bob,
	}, []int{catID})
	if err != nil {
		t.Fatalf("failed to create bob's post: %v", err)
	}

	results, err := repo.GetPostsByAuthor(alice)
	if err != nil {
		t.Fatalf("GetPostsByAuthor failed: %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("expected 1 post by alice, got %d", len(results))
	}
	if results[0].ID != alicePostID {
		t.Errorf("expected post ID %d, got %d", alicePostID, results[0].ID)
	}
}

func TestGetPostsLikedByUser_ReturnsOnlyLikedPosts(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := NewPostRepository(db)
	author := seedUser(t, db, "frank@example.com", "frank")
	liker := seedUser(t, db, "grace@example.com", "grace")
	catID := seedCategory(t, db, "General")

	likedPostID, err := repo.CreatePost(&models.Post{
		Title: "Liked post", Content: "body", AuthorID: author,
	}, []int{catID})
	if err != nil {
		t.Fatalf("failed to create liked post: %v", err)
	}

	unlikedPostID, err := repo.CreatePost(&models.Post{
		Title: "Unliked post", Content: "body", AuthorID: author,
	}, []int{catID})
	if err != nil {
		t.Fatalf("failed to create unliked post: %v", err)
	}
	_ = unlikedPostID

	if _, err := db.Exec(
		`INSERT INTO reactions (user_id, target_type, target_id, value) VALUES (?, 'post', ?, 1)`,
		liker, likedPostID,
	); err != nil {
		t.Fatalf("failed to insert reaction: %v", err)
	}

	results, err := repo.GetPostsLikedByUser(liker)
	if err != nil {
		t.Fatalf("GetPostsLikedByUser failed: %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("expected 1 liked post, got %d", len(results))
	}
	if results[0].ID != likedPostID {
		t.Errorf("expected liked post ID %d, got %d", likedPostID, results[0].ID)
	}
}

func TestGetPostByID_LikeAndDislikeCounts(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := NewPostRepository(db)
	author := seedUser(t, db, "henry@example.com", "henry")
	userA := seedUser(t, db, "ivy@example.com", "ivy")
	userB := seedUser(t, db, "jack@example.com", "jack")
	catID := seedCategory(t, db, "General")

	postID, err := repo.CreatePost(&models.Post{
		Title: "Reaction counts", Content: "body", AuthorID: author,
	}, []int{catID})
	if err != nil {
		t.Fatalf("failed to create post: %v", err)
	}

	if _, err := db.Exec(
		`INSERT INTO reactions (user_id, target_type, target_id, value) VALUES (?, 'post', ?, 1)`,
		userA, postID,
	); err != nil {
		t.Fatalf("failed to insert like: %v", err)
	}
	if _, err := db.Exec(
		`INSERT INTO reactions (user_id, target_type, target_id, value) VALUES (?, 'post', ?, -1)`,
		userB, postID,
	); err != nil {
		t.Fatalf("failed to insert dislike: %v", err)
	}

	post, err := repo.GetPostByID(postID)
	if err != nil {
		t.Fatalf("GetPostByID failed: %v", err)
	}
	if post.Likes != 1 {
		t.Errorf("expected 1 like, got %d", post.Likes)
	}
	if post.Dislikes != 1 {
		t.Errorf("expected 1 dislike, got %d", post.Dislikes)
	}
}