package transport

import "time"

type Post struct {
	ID           int        `json:"id"`
	Content      string     `json:"content"`
	ImagePath    string     `json:"image_path"`
	Author       PublicUser `json:"author"`
	Categories   []Category `json:"categories"`
	Likes        int        `json:"likes"`
	Dislikes     int        `json:"dislikes"`
	CommentCount int        `json:"comment_count"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}
