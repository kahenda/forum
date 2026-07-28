package posts

import (
	"database/sql"

	"github.com/kahenda/forum/internal/models"
)

// GetCategories fetches all available categories from the database
func GetCategories(db *sql.DB) ([]models.Category, error) {
	rows, err := db.Query("SELECT id, name FROM categories ORDER BY name")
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

// GetCategoryByID fetches a single category by its ID
func GetCategoryByID(db *sql.DB, id int) (*models.Category, error) {
	var cat models.Category
	err := db.QueryRow("SELECT id, name FROM categories WHERE id = ?", id).Scan(&cat.ID, &cat.Name)
	if err != nil {
		return nil, err
	}
	return &cat, nil
}
