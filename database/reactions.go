package database

func SaveReaction(userID int, targetID int, targetType string, reactionType string) error {
	// Check if same reaction already exists
	var existing string
	err := DB.QueryRow(`
		SELECT reaction_type FROM reactions
		WHERE user_id = ? AND target_type = ? AND target_id = ?
	`, userID, targetType, targetID).Scan(&existing)

	if err == nil && existing == reactionType {
		// Same reaction — remove the reaction go to 0
		_, err = DB.Exec(`
			DELETE FROM reactions
			WHERE user_id = ? AND target_type = ? AND target_id = ?
		`, userID, targetType, targetID)
		return err
	}
	_, err = DB.Exec(`
		INSERT INTO reactions (user_id, target_type, target_id, reaction_type)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(user_id, target_type, target_id)
		DO UPDATE SET reaction_type = excluded.reaction_type
	`, userID, targetType, targetID, reactionType)
	return err
}