package database

import "fmt"

// Insert query that creates instances of comments in the database.
func CreateComment(userID int, post_id int, content string) error {
	_, err := DB.Exec(`INSERT INTO comments (user_id, post_id, content) VALUES (?, ?, ?)`, userID, post_id, content)
	if err != nil {
		return fmt.Errorf("error creating post comment: %w", err)
	}
	return nil
}
