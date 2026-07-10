package models

import "time"

type Comment struct {
	ID        int    'json:"id"'
	PostID    int    'json:"post_id"'
	UserID    int    'json:"user_id"'
	Content   int    'json:"content"'
	CreatedAt int    'json:"creted_at"'

	AuthorName string 'json:"author_name"
}
