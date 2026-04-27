package models

import "time"

type User struct {
	ID         int       `json:"id"`
	Email      string    `json:"email"`
	Username   string    `json:"username"`
	Password   string    `json:"-"` // Hide password in JSON responses
	AvatarPath string    `json:"avatar_path"`
	CreatedAt  time.Time `json:"created_at"`
}

type Session struct {
	ID        string    `json:"id"`
	UserID    int       `json:"user_id"`
	ExpiresAt time.Time `json:"expires_at"`
}

type Post struct {
	ID           int       `json:"id"`
	UserID       int       `json:"user_id"`
	Username     string    `json:"username"` // Joined from users table
	Title        string    `json:"title"`
	Content      string    `json:"content"`
	ImagePath    string    `json:"image_path,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	Categories   []string  `json:"categories,omitempty"`
	LikeCount    int       `json:"like_count"`
	DislikeCount int       `json:"dislike_count"`
	CommentCount int       `json:"comment_count"`
}

type Comment struct {
	ID           int       `json:"id"`
	PostID       int       `json:"post_id"`
	UserID       int       `json:"user_id"`
	Username     string    `json:"username"`
	Content      string    `json:"content"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	LikeCount    int       `json:"like_count"`
	DislikeCount int       `json:"dislike_count"`
}

type Category struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type PostReaction struct {
	UserID    int       `json:"user_id"`
	PostID    int       `json:"post_id,omitempty"`
	LikeType  int       `json:"like_type"` // 1 = like, -1 = dislike
	Emoji     string    `json:"emoji"`
	CreatedAt time.Time `json:"created_at"`
}

type CommentReaction struct {
	UserID    int       `json:"user_id"`
	CommentID int       `json:"comment_id,omitempty"`
	LikeType  int       `json:"like_type"` // 1 = like, -1 = dislike
	Emoji     string    `json:"emoji"`
	CreatedAt time.Time `json:"created_at"`
}
