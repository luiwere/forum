package database

import (
	"database/sql"
	"fmt"
	"net/http"
	"time"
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
	var expiredAtStr string

	// Fetch only the user_id and raw text string from SQLite, remove sql time calculations
	query := `SELECT user_id, expired_at FROM sessions WHERE token = ?`

	err := DB.QueryRow(query, token).Scan(&userID, &expiredAtStr)
	if err != nil {
		return 0, err
	}

	//Safely parse the timestamp using Go's native clock engine instead of SQLite
	expiredAt, err := time.Parse(time.RFC3339, expiredAtStr)
	if err != nil {
		expiredAt, err = time.Parse("2006-01-02 15:04:05", expiredAtStr)
	}

	//If parsing time failed return this error
	if err != nil || time.Now().After(expiredAt) {
		return 0, fmt.Errorf("session token has expired or is invalid")
	}

	return userID, nil
}
