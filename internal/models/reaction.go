package models

type ReactionType int

const (
	Like    ReactionType = 1
	Dislike ReactionType = -1
)

// Reaction represents a user liking or disliking a target (either a post or a comment).
type Reaction struct {
	ID         int          `json:"id"`
	UserID     int          `json:"user_id"`
	TargetType string       `json:"target_type"`
	TargetID   int          `json:"target_id"`   
	Type       ReactionType `json:"type"`        
}
