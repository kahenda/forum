package models

import "time"

// Post represents a forum post
type Post struct {
	ID           int        `json:"id"`
	Title        string     `json:"title"`
	Content      string     `json:"content"`
	AuthorID     int        `json:"author_id"`
	Author       string     `json:"author"`
	CreatedAt    time.Time  `json:"created_at"`
	Categories   []Category `json:"categories"`
	Likes        int        `json:"likes"`
	Dislikes     int        `json:"dislikes"`
	CommentCount int        `json:"comment_count"` // populated later by Person 5's join
}

// Category represents a post category
type Category struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// PostWithDetails extends Post with viewer-specific reaction state
type PostWithDetails struct {
	Post
	IsLikedByUser    bool `json:"is_liked_by_user"`
	IsDislikedByUser bool `json:"is_disliked_by_user"`
}
