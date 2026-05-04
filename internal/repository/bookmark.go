package repository

import (
	"database/sql"
	"strings"
	"time"

	"github.com/drussel5/Cursor-AI-Super-Fun-Time/internal/model"
)

type BookmarkRepository struct {
	db *sql.DB
}

func NewBookmarkRepository(db *sql.DB) *BookmarkRepository {
	return &BookmarkRepository{db: db}
}

func (r *BookmarkRepository) Init() error {
	query := `
	CREATE TABLE IF NOT EXISTS bookmarks (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		url TEXT NOT NULL,
		title TEXT NOT NULL,
		tags TEXT NOT NULL DEFAULT '',
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	);`
	_, err := r.db.Exec(query)
	return err
}

func (r *BookmarkRepository) Create(req model.CreateBookmarkRequest) (model.Bookmark, error) {
	tags := strings.Join(req.Tags, ",")
	now := time.Now().UTC()

	result, err := r.db.Exec(
		"INSERT INTO bookmarks (url, title, tags, created_at, updated_at) VALUES (?, ?, ?, ?, ?)",
		req.URL, req.Title, tags, now, now,
	)
	if err != nil {
		return model.Bookmark{}, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return model.Bookmark{}, err
	}

	return model.Bookmark{
		ID:        id,
		URL:       req.URL,
		Title:     req.Title,
		Tags:      req.Tags,
		CreatedAt: now,
		UpdatedAt: now,
	}, nil
}

func (r *BookmarkRepository) GetByID(id int64) (model.Bookmark, error) {
	var b model.Bookmark
	var tags string

	err := r.db.QueryRow(
		"SELECT id, url, title, tags, created_at, updated_at FROM bookmarks WHERE id = ?", id,
	).Scan(&b.ID, &b.URL, &b.Title, &tags, &b.CreatedAt, &b.UpdatedAt)
	if err != nil {
		return model.Bookmark{}, err
	}

	b.Tags = parseTags(tags)
	return b, nil
}

func (r *BookmarkRepository) List(tag string) ([]model.Bookmark, error) {
	var rows *sql.Rows
	var err error

	if tag != "" {
		rows, err = r.db.Query(
			"SELECT id, url, title, tags, created_at, updated_at FROM bookmarks WHERE tags LIKE ? ORDER BY created_at DESC",
			"%"+tag+"%",
		)
	} else {
		rows, err = r.db.Query(
			"SELECT id, url, title, tags, created_at, updated_at FROM bookmarks ORDER BY created_at DESC",
		)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var bookmarks []model.Bookmark
	for rows.Next() {
		var b model.Bookmark
		var tags string
		if err := rows.Scan(&b.ID, &b.URL, &b.Title, &tags, &b.CreatedAt, &b.UpdatedAt); err != nil {
			return nil, err
		}
		b.Tags = parseTags(tags)
		bookmarks = append(bookmarks, b)
	}

	return bookmarks, rows.Err()
}

func (r *BookmarkRepository) Update(id int64, req model.UpdateBookmarkRequest) (model.Bookmark, error) {
	existing, err := r.GetByID(id)
	if err != nil {
		return model.Bookmark{}, err
	}

	if req.URL != nil {
		existing.URL = *req.URL
	}
	if req.Title != nil {
		existing.Title = *req.Title
	}
	if req.Tags != nil {
		existing.Tags = *req.Tags
	}

	now := time.Now().UTC()
	tags := strings.Join(existing.Tags, ",")

	_, err = r.db.Exec(
		"UPDATE bookmarks SET url = ?, title = ?, tags = ?, updated_at = ? WHERE id = ?",
		existing.URL, existing.Title, tags, now, id,
	)
	if err != nil {
		return model.Bookmark{}, err
	}

	existing.UpdatedAt = now
	return existing, nil
}

func (r *BookmarkRepository) Delete(id int64) error {
	result, err := r.db.Exec("DELETE FROM bookmarks WHERE id = ?", id)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func (r *BookmarkRepository) ListTags() ([]string, error) {
	rows, err := r.db.Query("SELECT DISTINCT tags FROM bookmarks WHERE tags != ''")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tagSet := make(map[string]struct{})
	for rows.Next() {
		var tags string
		if err := rows.Scan(&tags); err != nil {
			return nil, err
		}
		for _, t := range parseTags(tags) {
			tagSet[t] = struct{}{}
		}
	}

	var result []string
	for t := range tagSet {
		result = append(result, t)
	}
	return result, rows.Err()
}

func parseTags(s string) []string {
	if s == "" {
		return []string{}
	}
	parts := strings.Split(s, ",")
	var tags []string
	for _, p := range parts {
		trimmed := strings.TrimSpace(p)
		if trimmed != "" {
			tags = append(tags, trimmed)
		}
	}
	return tags
}
