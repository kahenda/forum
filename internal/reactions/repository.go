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
	return &Repository{
		db: db,
	}
}

// ToggleReaction toggles or switches a user's reaction.
//
// Behaviour:
//
//	no reaction + like      -> insert like
//	no reaction + dislike   -> insert dislike
//	like + like             -> remove
//	dislike + dislike       -> remove
//	like + dislike          -> switch
//	dislike + like          -> switch
func (r *Repository) ToggleReaction(
	userID int,
	targetType string,
	targetID int,
	reactionType models.ReactionType,
) error {

	if targetType != "post" && targetType != "comment" {
		return errors.New("invalid target type")
	}

	tx, err := r.db.Begin()
	if err != nil {
		return err
	}

	defer func() {
		_ = tx.Rollback()
	}()

	var current models.ReactionType

	err = tx.QueryRow(`
		SELECT value
		FROM reactions
		WHERE user_id = ?
		  AND target_type = ?
		  AND target_id = ?
	`,
		userID,
		targetType,
		targetID,
	).Scan(&current)

	switch {

	case errors.Is(err, sql.ErrNoRows):

		_, err = tx.Exec(`
			INSERT INTO reactions (
				user_id,
				target_type,
				target_id,
				value
			)
			VALUES (?, ?, ?, ?)
		`,
			userID,
			targetType,
			targetID,
			reactionType,
		)

		if err != nil {
			return err
		}

	case err != nil:

		return err

	default:

		if current == reactionType {

			_, err = tx.Exec(`
				DELETE
				FROM reactions
				WHERE user_id = ?
				  AND target_type = ?
				  AND target_id = ?
			`,
				userID,
				targetType,
				targetID,
			)

			if err != nil {
				return err
			}

		} else {

			_, err = tx.Exec(`
				UPDATE reactions
				SET value = ?
				WHERE user_id = ?
				  AND target_type = ?
				  AND target_id = ?
			`,
				reactionType,
				userID,
				targetType,
				targetID,
			)

			if err != nil {
				return err
			}
		}
	}

	return tx.Commit()
}

// GetCounts returns the number of likes and dislikes for a target.
func (r *Repository) GetCounts(
	targetType string,
	targetID int,
) (likes int, dislikes int, err error) {

	if targetType != "post" && targetType != "comment" {
		return 0, 0, errors.New("invalid target type")
	}

	err = r.db.QueryRow(`
		SELECT
			COALESCE(SUM(CASE WHEN value = 1 THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN value = -1 THEN 1 ELSE 0 END), 0)
		FROM reactions
		WHERE target_type = ?
		  AND target_id = ?
	`,
		targetType,
		targetID,
	).Scan(&likes, &dislikes)

	return
}
