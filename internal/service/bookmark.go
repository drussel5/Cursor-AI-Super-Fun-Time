package service

import (
	"errors"
	"net/url"
	"strings"

	"github.com/drussel5/Cursor-AI-Super-Fun-Time/internal/model"
	"github.com/drussel5/Cursor-AI-Super-Fun-Time/internal/repository"
)

var (
	ErrInvalidURL   = errors.New("invalid or empty URL")
	ErrInvalidTitle = errors.New("title cannot be empty")
	ErrNotFound     = errors.New("bookmark not found")
)

type BookmarkService struct {
	repo *repository.BookmarkRepository
}

func NewBookmarkService(repo *repository.BookmarkRepository) *BookmarkService {
	return &BookmarkService{repo: repo}
}

func (s *BookmarkService) Create(req model.CreateBookmarkRequest) (model.Bookmark, error) {
	req.URL = strings.TrimSpace(req.URL)
	req.Title = strings.TrimSpace(req.Title)

	if req.URL == "" {
		return model.Bookmark{}, ErrInvalidURL
	}
	if _, err := url.ParseRequestURI(req.URL); err != nil {
		return model.Bookmark{}, ErrInvalidURL
	}
	if req.Title == "" {
		return model.Bookmark{}, ErrInvalidTitle
	}

	if req.Tags == nil {
		req.Tags = []string{}
	}

	return s.repo.Create(req)
}

func (s *BookmarkService) GetByID(id int64) (model.Bookmark, error) {
	b, err := s.repo.GetByID(id)
	if err != nil {
		return model.Bookmark{}, ErrNotFound
	}
	return b, nil
}

func (s *BookmarkService) List(tag string) ([]model.Bookmark, error) {
	bookmarks, err := s.repo.List(strings.TrimSpace(tag))
	if err != nil {
		return nil, err
	}
	if bookmarks == nil {
		bookmarks = []model.Bookmark{}
	}
	return bookmarks, nil
}

func (s *BookmarkService) Update(id int64, req model.UpdateBookmarkRequest) (model.Bookmark, error) {
	if req.URL != nil {
		trimmed := strings.TrimSpace(*req.URL)
		if trimmed == "" {
			return model.Bookmark{}, ErrInvalidURL
		}
		if _, err := url.ParseRequestURI(trimmed); err != nil {
			return model.Bookmark{}, ErrInvalidURL
		}
		req.URL = &trimmed
	}
	if req.Title != nil {
		trimmed := strings.TrimSpace(*req.Title)
		if trimmed == "" {
			return model.Bookmark{}, ErrInvalidTitle
		}
		req.Title = &trimmed
	}

	b, err := s.repo.Update(id, req)
	if err != nil {
		return model.Bookmark{}, ErrNotFound
	}
	return b, nil
}

func (s *BookmarkService) Delete(id int64) error {
	if err := s.repo.Delete(id); err != nil {
		return ErrNotFound
	}
	return nil
}

func (s *BookmarkService) ListTags() ([]string, error) {
	tags, err := s.repo.ListTags()
	if err != nil {
		return nil, err
	}
	if tags == nil {
		tags = []string{}
	}
	return tags, nil
}
