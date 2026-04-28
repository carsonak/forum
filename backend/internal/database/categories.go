package database

import (
	"forum/backend/internal/models"
)

// GetAllCategories returns all categories
func (db *SQLiteStore) GetAllCategories() ([]models.Category, error) {
	query := `SELECT id, name FROM categories ORDER BY name`

	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []models.Category
	for rows.Next() {
		var category models.Category
		err := rows.Scan(&category.ID, &category.Name)
		if err != nil {
			return nil, err
		}
		categories = append(categories, category)
	}
	return categories, nil
}

// GetPostsByCategory returns all posts in a specific category
func (db *SQLiteStore) GetPostsByCategory(categoryID int) ([]models.Post, error) {
	query := `
        SELECT DISTINCT p.id, p.user_id, u.username, p.title, p.content, p.created_at, p.updated_at,
               COUNT(DISTINCT c.id) as comment_count,
               COALESCE(SUM(CASE WHEN pv.vote_type = 1 THEN 1 ELSE 0 END), 0) as like_count,
               COALESCE(SUM(CASE WHEN pv.vote_type = -1 THEN 1 ELSE 0 END), 0) as dislike_count
        FROM posts p
        JOIN users u ON p.user_id = u.id
        JOIN post_categories pc ON p.id = pc.post_id
        LEFT JOIN comments c ON p.id = c.post_id
        LEFT JOIN post_votes pv ON p.id = pv.post_id
        WHERE pc.category_id = ?
        GROUP BY p.id
        ORDER BY p.created_at DESC
    `

	rows, err := db.Query(query, categoryID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []models.Post
	for rows.Next() {
		var post models.Post
		err := rows.Scan(&post.ID, &post.UserID, &post.Username, &post.Title, &post.Content,
			&post.CreatedAt, &post.UpdatedAt, &post.CommentCount, &post.LikeCount, &post.DislikeCount)
		if err != nil {
			return nil, err
		}
		posts = append(posts, post)
	}
	return posts, nil
}

// CreateCategory creates a new category (admin function) and returns the full model
func (db *SQLiteStore) CreateCategory(name string) (*models.Category, error) {
	query := `INSERT INTO categories (name) VALUES (?)`
	result, err := db.Exec(query, name)
	if err != nil {
		return nil, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}
	return &models.Category{
		ID:   int(id),
		Name: name,
	}, nil
}

// GetCategoryByID retrieves a specific category by ID
func (db *SQLiteStore) GetCategoryByID(id int) (*models.Category, error) {
	query := `SELECT id, name FROM categories WHERE id = ?`
	var category models.Category
	err := db.QueryRow(query, id).Scan(&category.ID, &category.Name)
	if err != nil {
		return nil, err
	}
	return &category, nil
}
