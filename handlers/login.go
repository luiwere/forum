package handlers

import (
	"database/sql"
	"html/template"
	"net/http"
	"time"

	"forum/database"

	"golang.org/x/crypto/bcrypt"
)

type LoginPageData struct {
	Error string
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
		tmpl.Execute(w, nil)

	case http.MethodPost:

		email := r.FormValue("email")
		password := r.FormValue("password")

		if email == "" || password == "" {
			renderLoginError(w, "Email and password are required")
			return
		}

		var (
			id       int
			dbEmail  string
			dbPass   string
		)

		err := database.DB.QueryRow(
			"SELECT id, email, password FROM users WHERE email = ?",
			email,
		).Scan(&id, &dbEmail, &dbPass)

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

		_, err = database.DB.Exec(
			"INSERT INTO sessions (token, user_id, expired_at) VALUES (?, ?, ?)",
			token,
			id,
			time.Now().Add(24*time.Hour),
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

func renderLoginError(w http.ResponseWriter, msg string) {
	tmpl, err := template.ParseFiles("templates/login.html")
	if err != nil {
		http.Error(w, msg, http.StatusInternalServerError)
		return
	}

	tmpl.Execute(w, LoginPageData{
		Error: msg,
	})
}