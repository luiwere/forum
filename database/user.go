package database

import (
	"database/sql"
	"errors"
	"fmt"
)

type User struct {
	ID       int
	FullName string
	Username string
	Email    string
	Password string
}

func GetUserByEmail(email string) (*User, error) {
	query := `SELECT id, full_name, user_name, email, password FROM users WHERE email = ?;`

	var u User

	err := DB.QueryRow(query, email).Scan(&u.ID, &u.FullName, &u.Username, &u.Email, &u.Password)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to fetch user: %w", err)
	}
	return &u, nil
}
