package post

import "time"

// PostResponse 文章响应
type PostResponse struct {
	ID            uint       `json:"id"`
	Title         string     `json:"title"`
	Content       string     `json:"content"`
	Excerpt       string     `json:"excerpt"`
	Slug          string     `json:"slug"`
	Status        string     `json:"status"`
	CommentStatus string     `json:"comment_status"`
	CommentCount  int        `json:"comment_count"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
	PublishedAt   *time.Time `json:"published_at,omitempty"`
	AuthorID      uint       `json:"author_id"`
}