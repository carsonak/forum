package transport

import "time"

type Category struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type Comment struct {
	ID        int        `json:"id"`
	PostID    int        `json:"post_id"`
	Author    PublicUser `json:"author"`
	Content   string     `json:"content"`
	Likes     int        `json:"likes"`
	Dislikes  int        `json:"dislikes"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

type Post struct {
	ID           int        `json:"id"`
	Content      string     `json:"content"`
	ImagePath    string     `json:"image_path,omitempty"`
	Author       PublicUser `json:"author"`
	Categories   []Category `json:"categories"`
	Likes        int        `json:"likes"`
	Dislikes     int        `json:"dislikes"`
	CommentCount int        `json:"comment_count"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

type PostReaction struct {
	UserID    int       `json:"user_id"`
	PostID    int       `json:"post_id"`
	LikeType  string    `json:"like_type"`
	CreatedAt time.Time `json:"created_at"`
}

type CommentReaction struct {
	UserID    int       `json:"user_id"`
	CommentID int       `json:"comment_id"`
	LikeType  string    `json:"like_type"`
	CreatedAt time.Time `json:"created_at"`
}

type Session struct {
	ID        string    `json:"id"`
	UserID    int       `json:"user_id"`
	ExpiresAt time.Time `json:"expires_at"`
}

type PublicUser struct {
	ID         int       `json:"id"`
	Username   string    `json:"username"`
	AvatarPath string    `json:"avatar_path"`
	CreatedAt  time.Time `json:"created_at"`
}

type PrivateUser struct {
	ID         int       `json:"id"`
	Username   string    `json:"username"`
	Email      string    `json:"email"`
	Password   string    `json:"password"`
	AvatarPath string    `json:"avatar_path"`
	CreatedAt  time.Time `json:"created_at"`
}
