package database

import (
    "database/sql"
    "forum/backend/models"
)

// GetCommentsByPostID returns all comments on a specific post
func GetCommentsByPostID(postID int) ([]models.Comment, error) {
    query := `
        SELECT c.id, c.post_id, c.user_id, u.username, c.content, c.created_at, c.updated_at,
               COALESCE(SUM(CASE WHEN cv.vote_type = 1 THEN 1 ELSE 0 END), 0) as like_count,
               COALESCE(SUM(CASE WHEN cv.vote_type = -1 THEN 1 ELSE 0 END), 0) as dislike_count
        FROM comments c
        JOIN users u ON c.user_id = u.id
        LEFT JOIN comment_votes cv ON c.id = cv.comment_id
        WHERE c.post_id = ?
        GROUP BY c.id
        ORDER BY c.created_at ASC
    `
    
    rows, err := DB.Query(query, postID)
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    
    var comments []models.Comment
    for rows.Next() {
        var comment models.Comment
        err := rows.Scan(&comment.ID, &comment.PostID, &comment.UserID, &comment.Username,
            &comment.Content, &comment.CreatedAt, &comment.UpdatedAt, &comment.LikeCount, &comment.DislikeCount)
        if err != nil {
            return nil, err
        }
        comments = append(comments, comment)
    }
    return comments, nil
}

// CreateComment inserts a new comment on a post
func CreateComment(postID, userID int, content string) (int64, error) {
    query := `INSERT INTO comments (post_id, user_id, content) VALUES (?, ?, ?)`
    result, err := DB.Exec(query, postID, userID, content)
    if err != nil {
        return 0, err
    }
    return result.LastInsertId()
}

// UpdateComment updates a specific comment
func UpdateComment(commentID int, content string) error {
    query := `UPDATE comments SET content = ? WHERE id = ?`
    _, err := DB.Exec(query, content, commentID)
    return err
}

// DeleteComment deletes a specific comment
func DeleteComment(commentID int) error {
    query := `DELETE FROM comments WHERE id = ?`
    _, err := DB.Exec(query, commentID)
    return err
}

// GetCommentByID retrieves a specific comment (for ownership checks)
func GetCommentByID(commentID int) (*models.Comment, error) {
    query := `SELECT id, post_id, user_id, content FROM comments WHERE id = ?`
    
    var comment models.Comment
    err := DB.QueryRow(query, commentID).Scan(&comment.ID, &comment.PostID, &comment.UserID, &comment.Content)
    if err != nil {
        if err == sql.ErrNoRows {
            return nil, nil
        }
        return nil, err
    }
    return &comment, nil
}
