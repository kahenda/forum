package posts

import (
	"database/sql"
	"errors"
	"time"

	 "github.com/kahenda/forum/internal/models" 
	
)

// PostRepository handles all database operations related to posts.
type PostRepository struct {
	db *sql.DB
}

// NewPostRepository creates a new post repository instance.
func NewPostRepository(db *sql.DB) *PostRepository {
	return &PostRepository{db: db}
}



// basePostSelect is the shared SELECT used by every read query below.
// It hydrates a post with its author's username, like/dislike counts
// (from the polymorphic reactions table), and a comment count.
const basePostSelect = `
	SELECT
		p.id, p.title, p.content, p.user_id, p.created_at,
		u.username,
		(SELECT COUNT(*) FROM reactions r WHERE r.target_type = 'post' AND r.target_id = p.id AND r.value = 1)  AS likes,
		(SELECT COUNT(*) FROM reactions r WHERE r.target_type = 'post' AND r.target_id = p.id AND r.value = -1) AS dislikes,
		(SELECT COUNT(*) FROM comments c WHERE c.post_id = p.id) AS comment_count
	FROM posts p
	JOIN users u ON p.user_id = u.id
`

// CreatePost inserts a new post and links it to one or more categories.
// Runs inside a transaction so a partial failure never leaves an orphaned
// post with no categories attached.
func (r *PostRepository) CreatePost(post *models.Post, categoryIDs []int) (int, error) {
	if len(categoryIDs) == 0 {
		return 0, errors.New("at least one category is required")
	}

	tx, err := r.db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	post.CreatedAt = time.Now()
	result, err := tx.Exec(
		`INSERT INTO posts (user_id, title, content, created_at) VALUES (?, ?, ?, ?)`,
		post.AuthorID, post.Title, post.Content, post.CreatedAt,
	)
	if err != nil {
		return 0, err
	}

	postID, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}

	for _, catID := range categoryIDs {
		if _, err := tx.Exec(
			`INSERT INTO post_categories (post_id, category_id) VALUES (?, ?)`,
			postID, catID,
		); err != nil {
			return 0, err
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return int(postID), nil
}

// GetPosts fetches all posts, newest first, for the main feed.
func (r *PostRepository) GetPosts() ([]models.Post, error) {
	rows, err := r.db.Query(basePostSelect + ` ORDER BY p.created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return r.scanPosts(rows)
}

// GetPostByID fetches a single post with its attached categories.
func (r *PostRepository) GetPostByID(postID int) (*models.Post, error) {
	row := r.db.QueryRow(basePostSelect+` WHERE p.id = ?`, postID)

	var post models.Post
	if err := row.Scan(
		&post.ID, &post.Title, &post.Content, &post.AuthorID,
		&post.CreatedAt, &post.Author, &post.Likes, &post.Dislikes, &post.CommentCount,
	); err != nil {
		return nil, err
	}

	categories, err := r.getCategoriesForPost(postID)
	if err != nil {
		return nil, err
	}
	post.Categories = categories
	return &post, nil
}

// GetPostsByCategory filters posts by a single category ID.
// Used by the filters package to power the "subforum" view.
func (r *PostRepository) GetPostsByCategory(categoryID int) ([]models.Post, error) {
	query := basePostSelect + `
		JOIN post_categories pc ON p.id = pc.post_id
		WHERE pc.category_id = ?
		ORDER BY p.created_at DESC
	`
	rows, err := r.db.Query(query, categoryID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return r.scanPosts(rows)
}

// GetPostsByAuthor filters posts created by a specific user.
// Used by the filters package to power "my posts" for logged-in users.
func (r *PostRepository) GetPostsByAuthor(authorID int) ([]models.Post, error) {
	rows, err := r.db.Query(basePostSelect+` WHERE p.user_id = ? ORDER BY p.created_at DESC`, authorID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return r.scanPosts(rows)
}

// GetPostsLikedByUser fetches posts a given user has liked (value = 1).
// Used by the filters package to power "liked posts" for logged-in users.
func (r *PostRepository) GetPostsLikedByUser(userID int) ([]models.Post, error) {
	query := basePostSelect + `
		JOIN reactions r2 ON r2.target_type = 'post' AND r2.target_id = p.id
		WHERE r2.user_id = ? AND r2.value = 1
		ORDER BY p.created_at DESC
	`
	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return r.scanPosts(rows)
}

// scanPosts is a shared row-scanning helper to avoid duplicating scan logic
// across GetPosts, GetPostsByCategory, GetPostsByAuthor, and GetPostsLikedByUser.
func (r *PostRepository) scanPosts(rows *sql.Rows) ([]models.Post, error) {
	var posts []models.Post
	for rows.Next() {
		var post models.Post
		if err := rows.Scan(
			&post.ID, &post.Title, &post.Content, &post.AuthorID,
			&post.CreatedAt, &post.Author, &post.Likes, &post.Dislikes, &post.CommentCount,
		); err != nil {
			return nil, err
		}
		categories, err := r.getCategoriesForPost(post.ID)
		if err != nil {
			return nil, err
		}
		post.Categories = categories
		posts = append(posts, post)
	}
	return posts, rows.Err()
}

// getCategoriesForPost fetches all categories attached to a given post
// via the post_categories join table.
func (r *PostRepository) getCategoriesForPost(postID int) ([]models.Category, error) {
	rows, err := r.db.Query(`
		SELECT c.id, c.name
		FROM categories c
		JOIN post_categories pc ON c.id = pc.category_id
		WHERE pc.post_id = ?
	`, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []models.Category
	for rows.Next() {
		var cat models.Category
		if err := rows.Scan(&cat.ID, &cat.Name); err != nil {
			return nil, err
		}
		categories = append(categories, cat)
	}
	return categories, rows.Err()
}