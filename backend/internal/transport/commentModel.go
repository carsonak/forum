package transport

import "time"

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
