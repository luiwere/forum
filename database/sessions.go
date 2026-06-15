package database

import (
	"database/sql"
	"errors"
	"fmt"
	"time"
)

type Session struct {
	ID        int
	Token    string
	UserID    int
	ExpiredAt time.Time
	CreatedAt time.Time
}

// creating a session
func CreateSession(token string, userID int, duration time.Duration) error {
	expiryTime := time.Now().Add(duration)

	query := `

			INSERT INTO sessions (token, user_id, expired_at)
			VALUES (?,?,?);
	`

	_, err := DB.Exec(query, token, userID, expiryTime)
	if err != nil {
		return fmt.Errorf("failed to save session to database: %w", err)
	}
	return nil
}

// reseting the inactivity sessioin
func GetSessionByToken(token string, inactivityDuration time.Duration) (int, error) {
	query := `SELECT user_id, expired_at FROM sessions WHERE token = ?;`

	var userID int
	var expiredAt time.Time

	err := DB.QueryRow(query, token).Scan(&userID, &expiredAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, fmt.Errorf("session token not found")
		}
		return 0, fmt.Errorf("failed to query session: %w", err)
	}
	// checking if it already expired (time exeeded of inactivity)
	if expiredAt.Before(time.Now()) {
		_ = DeleteSession(token)
		return 0, fmt.Errorf("session has expired due to inactivity")
	}

	// refreshing the timer if user is active
	newExpiryTime := time.Now().Add(inactivityDuration)

	updateQuery := `UPDATE sessions SET expired_at = ? WHERE token = ?;`
	_, err = DB.Exec(updateQuery, newExpiryTime, token)
	if err != nil {
		fmt.Printf("warning: failed to extend session inactivity time: %v\n", err)
	}

	return userID, nil
}

func DeleteSession(token string) error {
	query := `DELETE FROM sessions WHERE token = ?;`

	_, err := DB.Exec(query, token)
	if err != nil {
		return fmt.Errorf("failed to delete session: %w", err)
	}
	return nil
}
