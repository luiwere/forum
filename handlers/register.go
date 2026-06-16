package handlers

import (
	"html/template"
	"net/http"
	"strings"

	"forum/database"
)

type RegisterPageData struct {
	Error string
}

func RegisterHandler(w http.ResponseWriter, r *http.Request) {

	switch r.Method {

	case http.MethodGet:
		tmpl, err := template.ParseFiles("templates/register.html")
		if err != nil {
			http.Error(w, "Unable to load register page", http.StatusInternalServerError)
			return
		}

		tmpl.Execute(w, nil)

	case http.MethodPost:

		username := strings.TrimSpace(r.FormValue("username"))
		email := strings.TrimSpace(r.FormValue("email"))
		password := r.FormValue("password")
		confirmPassword := r.FormValue("confirm_password")

		if username == "" || email == "" || password == "" {
			renderRegisterError(
				w,
				"All fields are required",
			)
			return
		}

		if password != confirmPassword {
			renderRegisterError(
				w,
				"Passwords do not match",
			)
			return
		}

		err := database.CreateUser(
			"",
			username,
			email,
			password,
		)

		if err != nil {
			renderRegisterError(
				w,
				err.Error(),
			)
			return
		}

		http.Redirect(
			w,
			r,
			"/login",
			http.StatusSeeOther,
		)

	default:
		http.Error(
			w,
			"Method not allowed",
			http.StatusMethodNotAllowed,
		)
	}
}

func renderRegisterError(w http.ResponseWriter, msg string) {
	tmpl, err := template.ParseFiles("templates/register.html")
	if err != nil {
		http.Error(w, msg, http.StatusInternalServerError)
		return
	}

	data := RegisterPageData{
		Error: msg,
	}

	tmpl.Execute(w, data)
}