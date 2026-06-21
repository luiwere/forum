package database

import (
	"database/sql"
	"fmt"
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

	//Select query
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

func GetUserIDByToken(token string) (int, error) {
	var userID int
	_, err := DB.Exec(`SELECT user_id FROM sessions WHERE token = ? AND expired_at > CURRENT_TIMESTAMP`)
	if err != nil {
		fmt.Errorf("Error fetching user_id %y", err)
	}
	return userID, err
}
