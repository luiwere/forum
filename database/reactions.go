package database

import "fmt"

func SaveReaction(userID int, targetID int, targetType string, reactionType string) error {
	query := `
		INSERT INTO reactions (user_id, target_type, target_id, reaction_type)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(user_id, target_type, target_id) 
		DO UPDATE SET reaction_type = excluded.reaction_type;
	`
	_, err := DB.Exec(query, userID, targetType, targetID, reactionType)
	if err != nil {
		return fmt.Errorf("failed to save reaction: %w", err)
	}
	return nil
}
