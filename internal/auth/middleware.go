package auth

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
)

const CookieName = "forum_session"

type contextKey string

const userIDKey contextKey = "userID"

// RequireAuth ensures the request is authenticated before allowing access.
func RequireAuth(db *sql.DB, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(CookieName)
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		userID, err := GetUserIDFromSession(db, cookie.Value)
		if err != nil {
			if errors.Is(err, ErrSessionExpired) || errors.Is(err, ErrSessionNotFound) {
				http.SetCookie(w, &http.Cookie{
					Name:   CookieName,
					Value:  "",
					Path:   "/",
					MaxAge: -1,
				})
			}

			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		ctx := context.WithValue(r.Context(), userIDKey, userID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// CurrentUserID returns the authenticated user's ID from the request context.
func CurrentUserID(r *http.Request) (int64, bool) {
	userID, ok := r.Context().Value(userIDKey).(int64)
	return userID, ok
}

// IsAuthenticated reports whether the request is authenticated.
func IsAuthenticated(r *http.Request) bool {
	_, ok := CurrentUserID(r)
	return ok
}

// OptionalAuth attaches the authenticated user's ID to the context if a
// valid session exists, but never blocks the request — used on public
// pages that behave differently for logged-in vs anonymous visitors.
func OptionalAuth(db *sql.DB, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(CookieName)
		if err != nil {
			next.ServeHTTP(w, r)
			return
		}

		userID, err := GetUserIDFromSession(db, cookie.Value)
		if err != nil {
			// Invalid/expired session — just proceed as anonymous, don't block.
			next.ServeHTTP(w, r)
			return
		}

		ctx := context.WithValue(r.Context(), userIDKey, userID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
