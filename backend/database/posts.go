package database

import (
    "database/sql"
    "forum/backend/models"
)

// GetAllPostsOrdered returns all posts ordered by creation date (newest first)
func GetAllPostsOrdered() ([]models.Post, error) {
    query := `
        SELECT p.id, p.user_id, u.username, p.title, p.content, p.created_at, p.updated_at,
               COUNT(DISTINCT c.id) as comment_count,
               COALESCE(SUM(CASE WHEN pv.vote_type = 1 THEN 1 ELSE 0 END), 0) as like_count,
               COALESCE(SUM(CASE WHEN pv.vote_type = -1 THEN 1 ELSE 0 END), 0) as dislike_count
        FROM posts p
        JOIN users u ON p.user_id = u.id
        LEFT JOIN comments c ON p.id = c.post_id
        LEFT JOIN post_votes pv ON p.id = pv.post_id
        GROUP BY p.id
        ORDER BY p.created_at DESC
    `
    
    rows, err := DB.Query(query)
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
        
        // Get categories for this post
        categories, err := GetPostCategories(post.ID)
        if err == nil {
            post.Categories = categories
        }
        
        posts = append(posts, post)
    }
    return posts, nil
}

// GetPostCategories returns category names for a post
func GetPostCategories(postID int) ([]string, error) {
    query := `
        SELECT c.name 
        FROM categories c
        JOIN post_categories pc ON c.id = pc.category_id
        WHERE pc.post_id = ?
    `
    
    rows, err := DB.Query(query, postID)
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

// CreatePost inserts a new post with categories
func CreatePost(userID int, title, content string, categoryIDs []int) (int64, error) {
    // Start a transaction
    tx, err := DB.Begin()
    if err != nil {
        return 0, err
    }
    defer tx.Rollback()
    
    // Insert the post
    query := `INSERT INTO posts (user_id, title, content) VALUES (?, ?, ?)`
    result, err := tx.Exec(query, userID, title, content)
    if err != nil {
        return 0, err
    }
    
    postID, err := result.LastInsertId()
    if err != nil {
        return 0, err
    }
    
    // Insert categories
    for _, categoryID := range categoryIDs {
        _, err = tx.Exec(`INSERT INTO post_categories (post_id, category_id) VALUES (?, ?)`, postID, categoryID)
        if err != nil {
            return 0, err
        }
    }
    
    // Commit transaction
    if err := tx.Commit(); err != nil {
        return 0, err
    }
    
    return postID, nil
}

// GetPostByID retrieves a specific post by ID
func GetPostByID(postID int) (*models.Post, error) {
    query := `
        SELECT p.id, p.user_id, u.username, p.title, p.content, p.created_at, p.updated_at,
               COUNT(DISTINCT c.id) as comment_count,
               COALESCE(SUM(CASE WHEN pv.vote_type = 1 THEN 1 ELSE 0 END), 0) as like_count,
               COALESCE(SUM(CASE WHEN pv.vote_type = -1 THEN 1 ELSE 0 END), 0) as dislike_count
        FROM posts p
        JOIN users u ON p.user_id = u.id
        LEFT JOIN comments c ON p.id = c.post_id
        LEFT JOIN post_votes pv ON p.id = pv.post_id
        WHERE p.id = ?
        GROUP BY p.id
    `
    
    var post models.Post
    err := DB.QueryRow(query, postID).Scan(&post.ID, &post.UserID, &post.Username, &post.Title,
        &post.Content, &post.CreatedAt, &post.UpdatedAt, &post.CommentCount, &post.LikeCount, &post.DislikeCount)
    if err != nil {
        if err == sql.ErrNoRows {
            return nil, nil
        }
        return nil, err
    }
    
    // Get categories
    categories, _ := GetPostCategories(postID)
    post.Categories = categories
    
    return &post, nil
}

// UpdatePost updates a post's title and content
func UpdatePost(postID int, title, content string) error {
    query := `UPDATE posts SET title = ?, content = ? WHERE id = ?`
    _, err := DB.Exec(query, title, content, postID)
    return err
}

// DeletePost deletes a post (cascade will delete comments and votes)
func DeletePost(postID int) error {
    query := `DELETE FROM posts WHERE id = ?`
    _, err := DB.Exec(query, postID)
    return err
}

// GetPostStats returns counts for a post
func GetPostStats(postID int) (likes, dislikes, comments int, err error) {
    query := `
        SELECT 
            COALESCE(SUM(CASE WHEN vote_type = 1 THEN 1 ELSE 0 END), 0) as likes,
            COALESCE(SUM(CASE WHEN vote_type = -1 THEN 1 ELSE 0 END), 0) as dislikes,
            COUNT(DISTINCT c.id) as comments
        FROM posts p
        LEFT JOIN post_votes pv ON p.id = pv.post_id
        LEFT JOIN comments c ON p.id = c.post_id
        WHERE p.id = ?
        GROUP BY p.id
    `
    
    err = DB.QueryRow(query, postID).Scan(&likes, &dislikes, &comments)
    return
}
