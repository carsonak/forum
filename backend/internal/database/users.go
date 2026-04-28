package database

import (
	"database/sql"
	"time"

	"forum/backend/internal/models"
)

// GetAllUsers returns all users
func (db *SQLiteStore) GetAllUsers() ([]models.User, error) {
	query := `SELECT id, email, username, avatar_path, created_at FROM users ORDER BY created_at DESC`

	rows, err := db.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var user models.User
		err := rows.Scan(&user.ID, &user.Email, &user.Username, &user.AvatarPath, &user.CreatedAt)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	return users, nil
}

// CreateUser inserts a new user and returns the full user model
func (db *SQLiteStore) CreateUser(email, username, avatarPath, passwordHash string) (*models.User, error) {
	query := `INSERT INTO users (email, username, avatar_path, password) VALUES (?, ?, ?, ?)`

	result, err := db.DB.Exec(query, email, username, avatarPath, passwordHash)
	if err != nil {
		return nil, err
	}

	userID, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	return &models.User{
		ID:         int(userID),
		Email:      email,
		Username:   username,
		AvatarPath: avatarPath,
		CreatedAt:  time.Now(),
	}, nil
}

// GetUserByID retrieves a user by ID
func (db *SQLiteStore) GetUserByID(userID int) (*models.User, error) {
	query := `SELECT id, email, username, avatar_path, created_at FROM users WHERE id = ?`

	var user models.User
	err := db.DB.QueryRow(query, userID).Scan(&user.ID, &user.Email, &user.Username, &user.AvatarPath, &user.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

// GetUserByEmail retrieves a user by email (for login)
func (db *SQLiteStore) GetUserByEmail(email string) (*models.User, error) {
	query := `SELECT id, email, username, avatar_path, password, created_at FROM users WHERE email = ?`

	var user models.User
	err := db.DB.QueryRow(query, email).Scan(&user.ID, &user.Email, &user.Username, &user.AvatarPath, &user.Password, &user.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

// GetUserByUsername retrieves a user by username (for registration check)
func (db *SQLiteStore) GetUserByUsername(username string) (*models.User, error) {
	query := `SELECT id, email, username, avatar_path, created_at FROM users WHERE username = ?`

	var user models.User
	err := db.DB.QueryRow(query, username).Scan(&user.ID, &user.Email, &user.Username, &user.AvatarPath, &user.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

// GetUserPosts gets all posts by a user
func (db *SQLiteStore) GetUserPosts(userID int) ([]models.Post, error) {
	query := `
        SELECT p.id, p.user_id, u.username, p.title, p.content, p.created_at, p.updated_at,
               COUNT(DISTINCT c.id) as comment_count,
               COALESCE(SUM(CASE WHEN pv.vote_type = 1 THEN 1 ELSE 0 END), 0) as like_count,
               COALESCE(SUM(CASE WHEN pv.vote_type = -1 THEN 1 ELSE 0 END), 0) as dislike_count
        FROM posts p
        JOIN users u ON p.user_id = u.id
        LEFT JOIN comments c ON p.id = c.post_id
        LEFT JOIN post_votes pv ON p.id = pv.post_id
        WHERE p.user_id = ?
        GROUP BY p.id
        ORDER BY p.created_at DESC
    `

	rows, err := db.DB.Query(query, userID)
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

// DeleteUser removes a user and all their associated data by ID.
func (db *SQLiteStore) DeleteUser(userID int) error {
	_, err := db.DB.Exec(`DELETE FROM users WHERE id = ?`, userID)
	return err
}

// UpdateUser updates the mutable fields of a user. Only non-nil pointers are applied.
func (db *SQLiteStore) UpdateUser(userID int, username, email, avatarPath, passwordHash *string) error {
	query := `UPDATE users SET
		username    = COALESCE(?, username),
		email       = COALESCE(?, email),
		avatar_path = COALESCE(?, avatar_path),
		password    = COALESCE(?, password)
	WHERE id = ?`
	_, err := db.DB.Exec(query, username, email, avatarPath, passwordHash, userID)
	return err
}

func (db *SQLiteStore) GetUserComments(userID int) ([]models.Comment, error) {
	query := `
        SELECT c.id, c.post_id, c.user_id, u.username, c.content, c.created_at, c.updated_at,
               COALESCE(SUM(CASE WHEN cv.vote_type = 1 THEN 1 ELSE 0 END), 0) as like_count,
               COALESCE(SUM(CASE WHEN cv.vote_type = -1 THEN 1 ELSE 0 END), 0) as dislike_count
        FROM comments c
        JOIN users u ON c.user_id = u.id
        LEFT JOIN comment_votes cv ON c.id = cv.comment_id
        WHERE c.user_id = ?
        GROUP BY c.id
        ORDER BY c.created_at DESC
    `

	rows, err := db.DB.Query(query, userID)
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

// GetUserLikes gets all posts liked by a user
func (db *SQLiteStore) GetUserLikes(userID int) ([]models.Post, error) {
	query := `
        SELECT p.id, p.user_id, u.username, p.title, p.content, p.created_at, p.updated_at,
               COUNT(DISTINCT c.id) as comment_count,
               COALESCE(SUM(CASE WHEN pv2.vote_type = 1 THEN 1 ELSE 0 END), 0) as like_count,
               COALESCE(SUM(CASE WHEN pv2.vote_type = -1 THEN 1 ELSE 0 END), 0) as dislike_count
        FROM post_votes pv
        JOIN posts p ON pv.post_id = p.id
        JOIN users u ON p.user_id = u.id
        LEFT JOIN comments c ON p.id = c.post_id
        LEFT JOIN post_votes pv2 ON p.id = pv2.post_id
        WHERE pv.user_id = ? AND pv.vote_type = 1
        GROUP BY p.id
        ORDER BY pv.created_at DESC
    `

	rows, err := db.DB.Query(query, userID)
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
