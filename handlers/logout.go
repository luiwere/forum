// handlers/logout.go
package handlers

import (
	"net/http"

	"forum/database"
)

func LogoutHandler(w http.ResponseWriter, r *http.Request) {

	cookie, err := r.Cookie("session_token")
	if err == nil {
		database.DB.Exec(
			"DELETE FROM sessions WHERE token = ?",
			cookie.Value,
		)
	}

	http.SetCookie(w, &http.Cookie{
		Name:   "session_token",
		Value:  "",
		Path:   "/",
		MaxAge: -1,
	})

	http.Redirect(w, r, "/", http.StatusSeeOther)
}