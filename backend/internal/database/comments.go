package database

import (
	"database/sql"
	"time"

	"forum/backend/internal/models"
)

// GetCommentsByPostID returns all comments on a specific post
func (db *SQLiteStore) GetCommentsByPostID(postID int) ([]models.Comment, error) {
	query := `
        SELECT c.id, c.post_id, c.user_id, u.username, c.content, c.created_at, c.updated_at
        FROM comments c
        JOIN users u ON c.user_id = u.id
        WHERE c.post_id = ?
        ORDER BY c.created_at ASC
    `

	rows, err := db.Query(query, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comments []models.Comment
	for rows.Next() {
		var comment models.Comment
		err := rows.Scan(&comment.ID, &comment.PostID, &comment.UserID, &comment.Username,
			&comment.Content, &comment.CreatedAt, &comment.UpdatedAt)
		if err != nil {
			return nil, err
		}

		// Use helper function to get reaction counts
		likes, dislikes, _ := db.GetCommentVoteCount(comment.ID)
		comment.LikeCount = likes
		comment.DislikeCount = dislikes

		comments = append(comments, comment)
	}
	return comments, nil
}

// CreateComment inserts a new comment on a post and returns the full comment model
func (db *SQLiteStore) CreateComment(postID, userID int, content string) (*models.Comment, error) {
	query := `INSERT INTO comments (post_id, user_id, content) VALUES (?, ?, ?)`
	result, err := db.Exec(query, postID, userID, content)
	if err != nil {
		return nil, err
	}
	commentID, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	// Fetch only the username
	var username string
	err = db.QueryRow(`SELECT username FROM users WHERE id = ?`, userID).Scan(&username)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	return &models.Comment{
		ID:           int(commentID),
		PostID:       postID,
		UserID:       userID,
		Username:     username,
		Content:      content,
		CreatedAt:    now,
		UpdatedAt:    now,
		LikeCount:    0,
		DislikeCount: 0,
	}, nil
}

// UpdateComment updates a specific comment
func (db *SQLiteStore) UpdateComment(commentID int, content string) error {
	query := `UPDATE comments SET content = ? WHERE id = ?`
	_, err := db.Exec(query, content, commentID)
	return err
}

// DeleteComment deletes a specific comment
func (db *SQLiteStore) DeleteComment(commentID int) error {
	query := `DELETE FROM comments WHERE id = ?`
	_, err := db.Exec(query, commentID)
	return err
}

// GetCommentByID retrieves a specific comment with full details
func (db *SQLiteStore) GetCommentByID(commentID int) (*models.Comment, error) {
	query := `
        SELECT c.id, c.post_id, c.user_id, u.username, c.content, c.created_at, c.updated_at
        FROM comments c
        JOIN users u ON c.user_id = u.id
        WHERE c.id = ?
    `

	var comment models.Comment
	err := db.QueryRow(query, commentID).Scan(&comment.ID, &comment.PostID, &comment.UserID, &comment.Username,
		&comment.Content, &comment.CreatedAt, &comment.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	// Use helper function to get reaction counts
	likes, dislikes, _ := db.GetCommentVoteCount(comment.ID)
	comment.LikeCount = likes
	comment.DislikeCount = dislikes

	return &comment, nil
}
