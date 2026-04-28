package database

import (
	"database/sql"
	"time"

	"forum/backend/internal/models"
)

// GetAllPostsOrdered returns all posts ordered by creation date (newest first)
func (db *SQLiteStore) GetAllPostsOrdered() ([]models.Post, error) {
	query := `
        SELECT p.id, p.user_id, u.username, p.title, p.content, p.created_at, p.updated_at
        FROM posts p
        JOIN users u ON p.user_id = u.id
        ORDER BY p.created_at DESC
    `

	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []models.Post
	for rows.Next() {
		var post models.Post
		err := rows.Scan(&post.ID, &post.UserID, &post.Username, &post.Title, &post.Content,
			&post.CreatedAt, &post.UpdatedAt)
		if err != nil {
			return nil, err
		}

		// Use helper function to get categories
		categories, err := db.GetPostCategories(post.ID)
		if err == nil {
			post.Categories = categories
		}

		// Use helper function for stats
		likes, dislikes, comments, _ := db.GetPostStats(post.ID)
		post.LikeCount = likes
		post.DislikeCount = dislikes
		post.CommentCount = comments

		posts = append(posts, post)
	}
	return posts, nil
}

// GetPostCategories returns category names for a post
func (db *SQLiteStore) GetPostCategories(postID int) ([]string, error) {
	query := `
        SELECT c.name
        FROM categories c
        JOIN post_categories pc ON c.id = pc.category_id
        WHERE pc.post_id = ?
    `

	rows, err := db.Query(query, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		categories = append(categories, name)
	}
	return categories, nil
}

// CreatePost inserts a new post with categories and returns the full post model
func (db *SQLiteStore) CreatePost(userID int, title, content string, categoryIDs []int) (*models.Post, error) {
	// Start a transaction
	tx, err := db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	// Insert the post
	query := `INSERT INTO posts (user_id, title, content) VALUES (?, ?, ?)`
	result, err := tx.Exec(query, userID, title, content)
	if err != nil {
		return nil, err
	}

	postID, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	// Insert categories
	for _, categoryID := range categoryIDs {
		_, err = tx.Exec(`INSERT INTO post_categories (post_id, category_id) VALUES (?, ?)`, postID, categoryID)
		if err != nil {
			return nil, err
		}
	}

	// Fetch username
	var username string
	err = tx.QueryRow(`SELECT username FROM users WHERE id = ?`, userID).Scan(&username)
	if err != nil {
		return nil, err
	}

	// Fetch category names
	var categoryNames []string
	if len(categoryIDs) > 0 {
		rows, err := tx.Query(`SELECT name FROM categories WHERE id IN (SELECT category_id FROM post_categories WHERE post_id = ?)`, postID)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var name string
				if err := rows.Scan(&name); err == nil {
					categoryNames = append(categoryNames, name)
				}
			}
		}
	}

	// Commit transaction
	if err := tx.Commit(); err != nil {
		return nil, err
	}

	now := time.Now()
	return &models.Post{
		ID:           int(postID),
		UserID:       userID,
		Username:     username,
		Title:        title,
		Content:      content,
		CreatedAt:    now,
		UpdatedAt:    now,
		Categories:   categoryNames,
		LikeCount:    0,
		DislikeCount: 0,
		CommentCount: 0,
	}, nil
}

// GetPostByID retrieves a specific post by ID
func (db *SQLiteStore) GetPostByID(postID int) (*models.Post, error) {
	query := `
        SELECT p.id, p.user_id, u.username, p.title, p.content, p.created_at, p.updated_at
        FROM posts p
        JOIN users u ON p.user_id = u.id
        WHERE p.id = ?
    `

	var post models.Post
	err := db.QueryRow(query, postID).Scan(&post.ID, &post.UserID, &post.Username, &post.Title,
		&post.Content, &post.CreatedAt, &post.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	// Use helper functions
	categories, _ := db.GetPostCategories(postID)
	post.Categories = categories

	likes, dislikes, comments, _ := db.GetPostStats(postID)
	post.LikeCount = likes
	post.DislikeCount = dislikes
	post.CommentCount = comments

	return &post, nil
}

// UpdatePost updates a post's title and content
func (db *SQLiteStore) UpdatePost(postID int, title, content string) error {
	query := `UPDATE posts SET title = ?, content = ? WHERE id = ?`
	_, err := db.Exec(query, title, content, postID)
	return err
}

// DeletePost deletes a post (cascade will delete comments and votes)
func (db *SQLiteStore) DeletePost(postID int) error {
	query := `DELETE FROM posts WHERE id = ?`
	_, err := db.Exec(query, postID)
	return err
}

// GetPostStats returns counts for a post
func (db *SQLiteStore) GetPostStats(postID int) (likes, dislikes, comments int, err error) {
	query := `
        SELECT
            (SELECT COUNT(*) FROM post_votes WHERE post_id = ? AND vote_type = 1) as likes,
            (SELECT COUNT(*) FROM post_votes WHERE post_id = ? AND vote_type = -1) as dislikes,
            (SELECT COUNT(*) FROM comments WHERE post_id = ?) as comments
    `
	err = db.QueryRow(query, postID, postID, postID).Scan(&likes, &dislikes, &comments)
	return
}
