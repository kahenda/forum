package auth

import (
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
)

const SessionDuration = 24 * time.Hour

var (
	ErrSessionNotFound = errors.New("session not found")
	ErrSessionExpired  = errors.New("session expired")
)

// CreateSession creates a new session for a user and returns the session token.
func CreateSession(db *sql.DB, userID int64) (string, error) {
	token := uuid.NewString()
	expiresAt := time.Now().Add(SessionDuration)

	tx, err := db.Begin()
	if err != nil {
		return "", err
	}
	defer tx.Rollback()

	// Remove any existing sessions for this user.
	if _, err := tx.Exec(`
		DELETE FROM sessions
		WHERE user_id = ?
	`, userID); err != nil {
		return "", err
	}

	// Create a new session.
	if _, err := tx.Exec(`
		INSERT INTO sessions(id, user_id, expires_at)
		VALUES(?,?,?)
	`, token, userID, expiresAt); err != nil {
		return "", err
	}

	if err := tx.Commit(); err != nil {
		return "", err
	}

	return token, nil
}

// GetUserIDFromSession retrieves the user ID associated with a session token.
// If the session has expired, it is automatically deleted.
func GetUserIDFromSession(db *sql.DB, token string) (int64, error) {
	var (
		userID    int64
		expiresAt time.Time
	)

	query := `
		SELECT user_id, expires_at
		FROM sessions
		WHERE id = ?
	`

	err := db.QueryRow(query, token).Scan(&userID, &expiresAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, ErrSessionNotFound
		}
		return 0, err
	}

	if time.Now().After(expiresAt) {
		_ = DeleteSession(db, token)
		return 0, ErrSessionExpired
	}

	return userID, nil
}

// DeleteSession removes a session from the database.
func DeleteSession(db *sql.DB, token string) error {
	query := `
		DELETE FROM sessions
		WHERE id = ?
	`

	_, err := db.Exec(query, token)
	return err
}

// CleanupExpiredSessions removes all expired sessions from the database.
func CleanupExpiredSessions(db *sql.DB) error {
	query := `
		DELETE FROM sessions
		WHERE expires_at < ?
	`

	_, err := db.Exec(query, time.Now())
	return err
}
