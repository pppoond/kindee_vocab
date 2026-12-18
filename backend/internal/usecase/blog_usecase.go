package usecase

import (
	"fmt"
	"strings"
	"time"

	"kindee-vocab-backend/internal/model"
	"kindee-vocab-backend/internal/repository"

	"github.com/google/uuid"
)

type CreateBlogInput struct {
	Title         string  `json:"title"`
	Slug          *string `json:"slug"`
	Summary       string  `json:"summary"`
	Content       string  `json:"content"`
	Category      string  `json:"category"`
	BadgeColor    string  `json:"badge_color"`
	CoverImageURL *string `json:"cover_image_url"`
	IsPublished   *bool   `json:"is_published"`
	IsPinned      *bool   `json:"is_pinned"`
}

type UpdateBlogInput struct {
	Title         *string `json:"title"`
	Slug          *string `json:"slug"`
	Summary       *string `json:"summary"`
	Content       *string `json:"content"`
	Category      *string `json:"category"`
	BadgeColor    *string `json:"badge_color"`
	CoverImageURL *string `json:"cover_image_url"`
	IsPublished   *bool   `json:"is_published"`
	IsPinned      *bool   `json:"is_pinned"`
}

type BlogUsecase interface {
	GetPublished() ([]model.Blog, error)
	GetAll() ([]model.Blog, error)
	Create(createdBy uuid.UUID, input CreateBlogInput) (*model.Blog, error)
	Update(id uuid.UUID, input UpdateBlogInput) (*model.Blog, error)
	Delete(id uuid.UUID) error
}

type blogUsecase struct {
	repo repository.BlogRepository
}

func NewBlogUsecase(repo repository.BlogRepository) BlogUsecase {
	return &blogUsecase{repo: repo}
}

func (u *blogUsecase) GetPublished() ([]model.Blog, error) {
	return u.repo.GetPublished()
}

func (u *blogUsecase) GetAll() ([]model.Blog, error) {
	return u.repo.GetAll()
}

func (u *blogUsecase) Create(createdBy uuid.UUID, input CreateBlogInput) (*model.Blog, error) {
	title := strings.TrimSpace(input.Title)
	summary := strings.TrimSpace(input.Summary)
	content := strings.TrimSpace(input.Content)
	if title == "" || summary == "" || content == "" {
		return nil, fmt.Errorf("title, summary, and content are required")
	}

	category := input.Category
	if category == "" {
		category = "update"
	}
	badgeColor := input.BadgeColor
	if badgeColor == "" {
		badgeColor = "amber"
	}

	isPublished := true
	if input.IsPublished != nil {
		isPublished = *input.IsPublished
	}
	isPinned := false
	if input.IsPinned != nil {
		isPinned = *input.IsPinned
	}

	now := time.Now().UTC()
	blog := &model.Blog{
		Title:         title,
		Slug:          input.Slug,
		Summary:       summary,
		Content:       content,
		Category:      category,
		BadgeColor:    badgeColor,
		CoverImageURL: input.CoverImageURL,
		IsPublished:   isPublished,
		IsPinned:      isPinned,
		CreatedBy:     &createdBy,
		PublishedAt:   &now,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	if err := u.repo.Create(blog); err != nil {
		return nil, err
	}
	return blog, nil
}

func (u *blogUsecase) Update(id uuid.UUID, input UpdateBlogInput) (*model.Blog, error) {
	updates := map[string]interface{}{
		"updated_at": time.Now().UTC(),
	}

	if input.Title != nil {
		updates["title"] = strings.TrimSpace(*input.Title)
	}
	if input.Slug != nil {
		updates["slug"] = input.Slug
	}
	if input.Summary != nil {
		updates["summary"] = strings.TrimSpace(*input.Summary)
	}
	if input.Content != nil {
		updates["content"] = strings.TrimSpace(*input.Content)
	}
	if input.Category != nil {
		updates["category"] = *input.Category
	}
	if input.BadgeColor != nil {
		updates["badge_color"] = *input.BadgeColor
	}
	if input.CoverImageURL != nil {
		val := strings.TrimSpace(*input.CoverImageURL)
		if val == "" {
			updates["cover_image_url"] = nil
		} else {
			updates["cover_image_url"] = val
		}
	}
	if input.IsPublished != nil {
		updates["is_published"] = *input.IsPublished
	}
	if input.IsPinned != nil {
		updates["is_pinned"] = *input.IsPinned
	}

	if err := u.repo.Update(id, updates); err != nil {
		return nil, err
	}
	return u.repo.GetByID(id)
}

func (u *blogUsecase) Delete(id uuid.UUID) error {
	return u.repo.Delete(id)
}
