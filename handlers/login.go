package handlers

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"html/template"
	"net/http"
	"strings"
	"time"

	"forum/database"

	"golang.org/x/crypto/bcrypt"
)

type LoginPageData struct {
	Error      string
	FormValues struct {
		Email string
	}
	FieldErrors struct {
		Email    string
		Password string
	}
}

func LoginHandler(w http.ResponseWriter, r *http.Request) {

	switch r.Method {

	case http.MethodGet:
		tmpl, err := template.ParseFiles("templates/login.html")
		if err != nil {
			http.Error(w, "Unable to load login page", http.StatusInternalServerError)
			return
		}

		tmpl.Execute(w, LoginPageData{})

	case http.MethodPost:

		email := strings.TrimSpace(r.FormValue("email"))
		password := r.FormValue("password")

		if email == "" || password == "" {
			renderLoginError(w, "Email and password are required")
			return
		}

		var (
			id     int
			dbPass string
		)

		//Select query
		err := database.DB.QueryRow(
			"SELECT id, password FROM users WHERE email = ?",
			email,
		).Scan(&id, &dbPass)

		if err == sql.ErrNoRows {
			renderLoginError(w, "Invalid email or password")
			return
		} else if err != nil {
			renderLoginError(w, "Server error")
			return
		}

		err = bcrypt.CompareHashAndPassword([]byte(dbPass), []byte(password))
		if err != nil {
			renderLoginError(w, "Invalid email or password")
			return
		}

		// create session
		token := generateToken()

		//Delete old sessions from other browsers (log out other sessions on different browsers)
		//Delete query.
		_, err = database.DB.Exec(
			"DELETE FROM sessions WHERE user_id = ?",
			id,
		)
		if err != nil {
			renderLoginError(w, "Server error clearing old session in old browser")
		}

		//Insert query
		_, err = database.DB.Exec(
			"INSERT INTO sessions (token, user_id, expired_at) VALUES (?, ?, ?)",
			token,
			id,
			time.Now().Add(24*time.Hour).Format(time.RFC3339),
		)

		if err != nil {
			renderLoginError(w, "Could not create session")
			return
		}

		http.SetCookie(w, &http.Cookie{
			Name:     "session_token",
			Value:    token,
			Path:     "/",
			HttpOnly: true,
			Expires:  time.Now().Add(24 * time.Hour),
		})

		http.Redirect(w, r, "/", http.StatusSeeOther)

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func renderLoginError(w http.ResponseWriter, msg string, email ...string) {
	tmpl, err := template.ParseFiles("templates/login.html")
	if err != nil {
		http.Error(w, msg, http.StatusInternalServerError)
		return
	}

	rememberedEmail := ""
	if len(email) > 0 {
		rememberedEmail = email[0]
	}

	tmpl.Execute(w, LoginPageData{
		Error: msg,
		FormValues: struct {
			Email string
		}{
			Email: rememberedEmail,
		},
	})
}

func generateToken() string {
	b := make([]byte, 32)
	rand.Read(b)
	return hex.EncodeToString(b)
}
