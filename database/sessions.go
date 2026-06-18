package database

import (
	"database/sql"
	"net/http"
)

type User struct {
	ID       int
	Username string
	Email    string
}

func GetCurrentUser(r *http.Request) (*User, error) {
	cookie, err := r.Cookie("session_token")
	if err != nil {
		return nil, nil // no session = not logged in
	}

	var user User

	query := `
		SELECT u.id, u.user_name, u.email
		FROM users u
		JOIN sessions s ON u.id = s.user_id
		WHERE s.token = ?
	`

	err = DB.QueryRow(query, cookie.Value).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	return &user, nil
}