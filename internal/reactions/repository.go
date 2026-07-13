package reactions

import (
	"database/sql"
	"errors"

	"github.com/kahenda/forum/internal/models"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// ToggleReaction handles the complete state machine for liking/disliking a target.
func (r *Repository) ToggleReaction(userID int, targetType string, targetID int, reactionType models.ReactionType) error {
	// Start a SQL transaction to ensure safety
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback() // Will safely roll back if we return early without committing

	// 1. Check if an entry already exists for this user and target
	checkQuery := `
		SELECT type FROM reactions 
		WHERE user_id = ? AND target_type = ? AND target_id = ?;
	`
	var currentType models.ReactionType
	err = tx.QueryRow(checkQuery, userID, targetType, targetID).Scan(&currentType)

	if errors.Is(err, sql.ErrNoRows) {
		// State A: No reaction exists yet -> INSERT new reaction
		insertQuery := `
			INSERT INTO reactions (user_id, target_type, target_id, type)
			VALUES (?, ?, ?, ?);
		`
		_, err = tx.Exec(insertQuery, userID, targetType, targetID, reactionType)
		if err != nil {
			return err
		}
	} else if err != nil {
		return err
	} else {
		// State B: Reaction exists. Evaluate if it's a toggle or a switch.
		if currentType == reactionType {
			// User clicked the exact same button -> DELETE (toggle off)
			deleteQuery := `
				DELETE FROM reactions 
				WHERE user_id = ? AND target_type = ? AND target_id = ?;
			`
			_, err = tx.Exec(deleteQuery, userID, targetType, targetID)
			if err != nil {
				return err
			}
		} else {
			// User clicked the opposite button -> UPDATE (switch vote)
			updateQuery := `
				UPDATE reactions SET type = ? 
				WHERE user_id = ? AND target_type = ? AND target_id = ?;
			`
			_, err = tx.Exec(updateQuery, reactionType, userID, targetType, targetID)
			if err != nil {
				return err
			}
		}
	}

	// Commit the changes cleanly if all operations succeeded
	return tx.Commit()
}

// GetCounts counts total likes and dislikes for any given post or comment.
func (r *Repository) GetCounts(targetType string, targetID int) (likes int, dislikes int, err error) {
	query := `
		SELECT 
			COALESCE(SUM(CASE WHEN type = 1 THEN 1 ELSE 0 END), 0) as likes,
			COALESCE(SUM(CASE WHEN type = -1 THEN 1 ELSE 0 END), 0) as dislikes
		FROM reactions
		WHERE target_type = ? AND target_id = ?;
	`
	err = r.db.QueryRow(query, targetType, targetID).Scan(&likes, &dislikes)
	return likes, dislikes, err
}