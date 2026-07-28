package auth

import (
	"database/sql"
	"errors"
	"log"
	"net/http"
	"net/mail"
	"strings"
	"time"

	"github.com/kahenda/forum/internal/httputil"
	"github.com/kahenda/forum/internal/models"
)

type AuthPageData struct {
	IsAuth bool
	Error  string
}

func Register(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			httputil.RenderTemplate(w, "register.html", AuthPageData{})
			return

		case http.MethodPost:
			if err := r.ParseForm(); err != nil {
				httputil.RenderTemplate(w, "register.html", AuthPageData{
					Error: "Invalid form submission.",
				})
				return
			}

			email := strings.TrimSpace(r.FormValue("email"))
			username := strings.TrimSpace(r.FormValue("username"))
			password := r.FormValue("password")

			if email == "" || username == "" || password == "" {
				httputil.RenderTemplate(w, "register.html", AuthPageData{
					Error: "All fields are required.",
				})
				return
			}

			if _, err := mail.ParseAddress(email); err != nil {
				httputil.RenderTemplate(w, "register.html", AuthPageData{
					Error: "Please enter a valid email address.",
				})
				return
			}

			if len(username) < 3 {
				httputil.RenderTemplate(w, "register.html", AuthPageData{
					Error: "Username must be at least 3 characters.",
				})
				return
			}

			if len(password) < 8 {
				httputil.RenderTemplate(w, "register.html", AuthPageData{
					Error: "Password must be at least 8 characters.",
				})
			}

			exists, err := emailOrUsernameExists(db, email, username)
			if err != nil {
				log.Println(err)
				httputil.InternalError(w, "Internal Server Error")
				return
			}

			if exists {
				httputil.RenderTemplate(w, "register.html", AuthPageData{
					Error: "Email or username already exists.",
				})
				return
			}

			hash, err := HashPassword(password)
			if err != nil {
				log.Println(err)
				httputil.InternalError(w, "Internal Server Error")
				return
			}

			_, err = db.Exec(`
				INSERT INTO users(email, username, password_hash)
				VALUES(?,?,?)
			`, email, username, hash)

			if err != nil {
				log.Println(err)
				httputil.InternalError(w, "Internal Server Error")
				return
			}

			http.Redirect(w, r, "/login", http.StatusSeeOther)

		default:
			httputil.MethodNotAllowed(w, "method not allowed")
		}
	}
}

func Login(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		switch r.Method {

		case http.MethodGet:
			httputil.RenderTemplate(w, "login.html", AuthPageData{})
			return

		case http.MethodPost:

			if err := r.ParseForm(); err != nil {
				httputil.RenderTemplate(w, "login.html", AuthPageData{
					Error: "Invalid form submission.",
				})
				return
			}

			login := strings.TrimSpace(r.FormValue("login"))
			password := r.FormValue("password")

			if login == "" || password == "" {
				httputil.RenderTemplate(w, "login.html", AuthPageData{
					Error: "All fields are required.",
				})
				return
			}

			user, err := findUserByLogin(db, login)
			if err != nil {

				if errors.Is(err, sql.ErrNoRows) {
					httputil.RenderTemplate(w, "login.html", AuthPageData{
						Error: "Invalid username/email or password.",
					})
					return
				}

				log.Println(err)
				httputil.InternalError(w, "Internal Server Error")
				return
			}

			if err := CheckPassword(user.PasswordHash, password); err != nil {
				httputil.RenderTemplate(w, "login.html", AuthPageData{
					Error: "Invalid username/email or password.",
				})
				return
			}

			token, err := CreateSession(db, user.ID)
			if err != nil {
				log.Println(err)
				httputil.InternalError(w, "Internal Server Error")
				return
			}

			http.SetCookie(w, &http.Cookie{
				Name:     CookieName,
				Value:    token,
				Path:     "/",
				HttpOnly: true,
				SameSite: http.SameSiteLaxMode,
				Secure:   false,
				Expires:  time.Now().Add(SessionDuration),
			})

			http.Redirect(w, r, "/", http.StatusSeeOther)

		default:
			httputil.MethodNotAllowed(w, "method not allowed")
		}
	}
}

func Logout(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		if r.Method != http.MethodPost {
			httputil.MethodNotAllowed(w, "method not allowed")
			return
		}

		cookie, err := r.Cookie(CookieName)
		if err == nil {
			_ = DeleteSession(db, cookie.Value)
		}

		http.SetCookie(w, &http.Cookie{
			Name:     CookieName,
			Value:    "",
			Path:     "/",
			HttpOnly: true,
			SameSite: http.SameSiteLaxMode,
			Secure:   false,
			MaxAge:   -1,
			Expires:  time.Unix(0, 0),
		})

		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}

func findUserByLogin(db *sql.DB, login string) (*models.User, error) {

	var user models.User

	err := db.QueryRow(`
		SELECT
			id,
			email,
			username,
			password_hash,
			created_at
		FROM users
		WHERE email = ?
		   OR username = ?
		LIMIT 1
	`, login, login).Scan(
		&user.ID,
		&user.Email,
		&user.Username,
		&user.PasswordHash,
		&user.CreatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func emailOrUsernameExists(db *sql.DB, email, username string) (bool, error) {

	var count int

	err := db.QueryRow(`
		SELECT COUNT(*)
		FROM users
		WHERE email = ?
		   OR username = ?
	`, email, username).Scan(&count)

	if err != nil {
		return false, err
	}

	return count > 0, nil
}
