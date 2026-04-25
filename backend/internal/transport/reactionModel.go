package transport

import "time"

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
