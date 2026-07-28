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

// NewPostRepository creates a new repository instance.
func NewPostRepository(db *sql.DB) *PostRepository {
	return &PostRepository{
		db: db,
	}
}

// Shared SELECT used by every read query.
const basePostSelect = `
	SELECT
		p.id,
		p.title,
		p.content,
		p.user_id,
		p.created_at,
		u.username,
		(
			SELECT COUNT(*)
			FROM reactions r
			WHERE r.target_type = 'post'
			  AND r.target_id = p.id
			  AND r.value = 1
		) AS likes,
		(
			SELECT COUNT(*)
			FROM reactions r
			WHERE r.target_type = 'post'
			  AND r.target_id = p.id
			  AND r.value = -1
		) AS dislikes,
		(
			SELECT COUNT(*)
			FROM comments c
			WHERE c.post_id = p.id
		) AS comment_count
	FROM posts p
	JOIN users u
		ON u.id = p.user_id
`

// CreatePost inserts a new post together with its categories.
func (r *PostRepository) CreatePost(post *models.Post, categoryIDs []int) (int, error) {

	if len(categoryIDs) == 0 {
		return 0, errors.New("at least one category is required")
	}

	tx, err := r.db.Begin()
	if err != nil {
		return 0, err
	}

	defer func() {
		_ = tx.Rollback()
	}()

	post.CreatedAt = time.Now()

	result, err := tx.Exec(
		`
		INSERT INTO posts
			(user_id, title, content, created_at)
		VALUES
			(?, ?, ?, ?)
		`,
		post.AuthorID,
		post.Title,
		post.Content,
		post.CreatedAt,
	)

	if err != nil {
		return 0, err
	}

	postID, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}

	for _, categoryID := range categoryIDs {

		_, err := tx.Exec(
			`
			INSERT INTO post_categories
				(post_id, category_id)
			VALUES
				(?, ?)
			`,
			postID,
			categoryID,
		)

		if err != nil {
			return 0, err
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}

	return int(postID), nil
}

// GetPosts returns every post ordered newest first.
func (r *PostRepository) GetPosts() ([]models.Post, error) {

	rows, err := r.db.Query(
		basePostSelect + `
		ORDER BY p.created_at DESC
	`,
	)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	return r.scanPosts(rows)
}

// GetPostByID returns one post.
func (r *PostRepository) GetPostByID(postID int) (*models.Post, error) {

	row := r.db.QueryRow(
		basePostSelect+`
		WHERE p.id = ?
	`,
		postID,
	)

	var post models.Post

	err := row.Scan(
		&post.ID,
		&post.Title,
		&post.Content,
		&post.AuthorID,
		&post.CreatedAt,
		&post.Author,
		&post.Likes,
		&post.Dislikes,
		&post.CommentCount,
	)

	if err != nil {
		return nil, err
	}

	categories, err := r.getCategoriesForPost(postID)
	if err != nil {
		return nil, err
	}

	post.Categories = categories

	return &post, nil
}

// GetPostsByCategory returns posts inside one category.
func (r *PostRepository) GetPostsByCategory(categoryID int) ([]models.Post, error) {

	query := basePostSelect + `
		JOIN post_categories pc
			ON pc.post_id = p.id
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

// GetPostsByAuthor returns posts created by one user.
func (r *PostRepository) GetPostsByAuthor(authorID int) ([]models.Post, error) {

	rows, err := r.db.Query(
		basePostSelect+`
		WHERE p.user_id = ?
		ORDER BY p.created_at DESC
	`,
		authorID,
	)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	return r.scanPosts(rows)
}

// GetPostsLikedByUser returns posts liked by a user.
func (r *PostRepository) GetPostsLikedByUser(userID int) ([]models.Post, error) {

	query := `
		SELECT DISTINCT
			p.id,
			p.title,
			p.content,
			p.user_id,
			p.created_at,
			u.username,
			(
				SELECT COUNT(*)
				FROM reactions r
				WHERE r.target_type='post'
				AND r.target_id=p.id
				AND r.value=1
			),
			(
				SELECT COUNT(*)
				FROM reactions r
				WHERE r.target_type='post'
				AND r.target_id=p.id
				AND r.value=-1
			),
			(
				SELECT COUNT(*)
				FROM comments c
				WHERE c.post_id=p.id
			)
		FROM posts p
		JOIN users u
			ON u.id = p.user_id
		JOIN reactions r2
			ON r2.target_type='post'
			AND r2.target_id=p.id
		WHERE r2.user_id = ?
		  AND r2.value = 1
		ORDER BY p.created_at DESC
	`

	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	return r.scanPosts(rows)
}

// scanPosts converts SQL rows into Post models.
func (r *PostRepository) scanPosts(rows *sql.Rows) ([]models.Post, error) {

	posts := make([]models.Post, 0)

	for rows.Next() {

		var post models.Post

		err := rows.Scan(
			&post.ID,
			&post.Title,
			&post.Content,
			&post.AuthorID,
			&post.CreatedAt,
			&post.Author,
			&post.Likes,
			&post.Dislikes,
			&post.CommentCount,
		)

		if err != nil {
			return nil, err
		}

		categories, err := r.getCategoriesForPost(post.ID)
		if err != nil {
			return nil, err
		}

		post.Categories = categories

		posts = append(posts, post)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return posts, nil
}

// getCategoriesForPost returns every category attached to one post.
func (r *PostRepository) getCategoriesForPost(postID int) ([]models.Category, error) {

	rows, err := r.db.Query(`
		SELECT
			c.id,
			c.name
		FROM categories c
		JOIN post_categories pc
			ON pc.category_id = c.id
		WHERE pc.post_id = ?
		ORDER BY c.name
	`, postID)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	categories := make([]models.Category, 0)

	for rows.Next() {

		var category models.Category

		if err := rows.Scan(&category.ID, &category.Name); err != nil {
			return nil, err
		}

		categories = append(categories, category)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return categories, nil
}
