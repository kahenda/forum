package auth

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

func setupTestDB(t *testing.T) *sql.DB {
	t.Helper()

	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("failed to open db: %v", err)
	}

	schema := `
	CREATE TABLE users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		email TEXT UNIQUE NOT NULL,
		username TEXT UNIQUE NOT NULL,
		password_hash TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE sessions (
		id TEXT PRIMARY KEY,
		user_id INTEGER NOT NULL,
		expires_at DATETIME NOT NULL
	);
	`

	_, err = db.Exec(schema)
	if err != nil {
		t.Fatalf("failed to create schema: %v", err)
	}

	return db
}

func createTestUser(t *testing.T, db *sql.DB) int64 {
	t.Helper()

	hash, err := HashPassword("password123")
	if err != nil {
		t.Fatal(err)
	}

	result, err := db.Exec(`
		INSERT INTO users(email, username, password_hash)
		VALUES(?,?,?)
	`, "john@example.com", "john", hash)

	if err != nil {
		t.Fatal(err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}

	return id
}

func TestHashPassword(t *testing.T) {
	hash, err := HashPassword("secret")
	if err != nil {
		t.Fatal(err)
	}

	if hash == "secret" {
		t.Fatal("password was not hashed")
	}
}

func TestCheckPasswordSuccess(t *testing.T) {
	hash, _ := HashPassword("secret")

	if err := CheckPassword(hash, "secret"); err != nil {
		t.Fatalf("expected password to match: %v", err)
	}
}

func TestCheckPasswordFailure(t *testing.T) {
	hash, _ := HashPassword("secret")

	if err := CheckPassword(hash, "wrong"); err == nil {
		t.Fatal("expected password mismatch")
	}
}

func TestCreateSession(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	userID := createTestUser(t, db)

	token, err := CreateSession(db, userID)
	if err != nil {
		t.Fatal(err)
	}

	if token == "" {
		t.Fatal("expected session token")
	}
}

func TestGetUserIDFromSession(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	userID := createTestUser(t, db)

	token, err := CreateSession(db, userID)
	if err != nil {
		t.Fatal(err)
	}

	got, err := GetUserIDFromSession(db, token)
	if err != nil {
		t.Fatal(err)
	}

	if got != userID {
		t.Fatalf("expected %d got %d", userID, got)
	}
}

func TestDeleteSession(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	userID := createTestUser(t, db)

	token, _ := CreateSession(db, userID)

	if err := DeleteSession(db, token); err != nil {
		t.Fatal(err)
	}

	_, err := GetUserIDFromSession(db, token)
	if err == nil {
		t.Fatal("expected deleted session")
	}
}

func TestExpiredSession(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	userID := createTestUser(t, db)

	token := "expired-session"

	_, err := db.Exec(`
		INSERT INTO sessions(id,user_id,expires_at)
		VALUES(?,?,?)
	`, token, userID, time.Now().Add(-time.Hour))

	if err != nil {
		t.Fatal(err)
	}

	_, err = GetUserIDFromSession(db, token)
	if err != ErrSessionExpired {
		t.Fatalf("expected ErrSessionExpired got %v", err)
	}
}

func TestRequireAuthRedirectsGuest(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	protected := RequireAuth(db, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	rec := httptest.NewRecorder()

	protected.ServeHTTP(rec, req)

	if rec.Code != http.StatusSeeOther {
		t.Fatalf("expected 303 got %d", rec.Code)
	}
}

func TestRequireAuthAllowsUser(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	userID := createTestUser(t, db)

	token, _ := CreateSession(db, userID)

	protected := RequireAuth(db, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		id, ok := CurrentUserID(r)
		if !ok {
			t.Fatal("expected authenticated user")
		}

		if id != userID {
			t.Fatalf("expected %d got %d", userID, id)
		}

		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.AddCookie(&http.Cookie{
		Name:  CookieName,
		Value: token,
	})

	rec := httptest.NewRecorder()

	protected.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 got %d", rec.Code)
	}
}
