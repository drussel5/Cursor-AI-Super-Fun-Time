package model

import "time"

type Bookmark struct {
	ID        int64     `json:"id"`
	URL       string    `json:"url"`
	Title     string    `json:"title"`
	Tags      []string  `json:"tags"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CreateBookmarkRequest struct {
	URL   string   `json:"url"`
	Title string   `json:"title"`
	Tags  []string `json:"tags"`
}

type UpdateBookmarkRequest struct {
	URL   *string  `json:"url,omitempty"`
	Title *string  `json:"title,omitempty"`
	Tags  *[]string `json:"tags,omitempty"`
}
