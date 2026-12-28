package usecase

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"

	"kindee-vocab-backend/internal/model"
	"kindee-vocab-backend/internal/repository"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type CreateStoryInput struct {
	Slug               string                 `json:"slug"`
	Title              string                 `json:"title"`
	TitleTH            string                 `json:"title_th"`
	Summary            string                 `json:"summary"`
	SummaryTH          string                 `json:"summary_th"`
	Content            string                 `json:"content"`
	ContentTH          string                 `json:"content_th"`
	Level              string                 `json:"level"`
	Category           string                 `json:"category"`
	ReadingTimeMinutes int                    `json:"reading_time_minutes"`
	VocabHighlights    []model.VocabHighlight `json:"vocab_highlights"`
	IsPublished        *bool                  `json:"is_published"`
}

type UpdateStoryInput struct {
	Slug               *string                 `json:"slug"`
	Title              *string                 `json:"title"`
	TitleTH            *string                 `json:"title_th"`
	Summary            *string                 `json:"summary"`
	SummaryTH          *string                 `json:"summary_th"`
	Content            *string                 `json:"content"`
	ContentTH          *string                 `json:"content_th"`
	Level              *string                 `json:"level"`
	Category           *string                 `json:"category"`
	ReadingTimeMinutes *int                    `json:"reading_time_minutes"`
	VocabHighlights    *[]model.VocabHighlight `json:"vocab_highlights"`
	IsPublished        *bool                   `json:"is_published"`
}

type StoryUsecase interface {
	GetPublished(category string, level string) ([]model.Story, error)
	GetPublishedBySlug(slug string) (*model.Story, error)
	GetAll() ([]model.Story, error)
	Create(input CreateStoryInput) (*model.Story, error)
	Update(id uuid.UUID, input UpdateStoryInput) (*model.Story, error)
	Delete(id uuid.UUID) error
}

type storyUsecase struct {
	repo repository.StoryRepository
}

func NewStoryUsecase(repo repository.StoryRepository) StoryUsecase {
	return &storyUsecase{repo: repo}
}

var nonAlnumRegex = regexp.MustCompile(`[^a-z0-9]+`)

func slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = nonAlnumRegex.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	return s
}

func sanitizeHighlights(highlights []model.VocabHighlight) []model.VocabHighlight {
	cleaned := make([]model.VocabHighlight, 0, len(highlights))
	for _, h := range highlights {
		word := strings.TrimSpace(h.Word)
		meaning := strings.TrimSpace(h.Meaning)
		if word == "" || meaning == "" {
			continue
		}
		cleaned = append(cleaned, model.VocabHighlight{
			Word:    word,
			Type:    strings.TrimSpace(h.Type),
			Meaning: meaning,
			Example: strings.TrimSpace(h.Example),
		})
	}
	return cleaned
}

func (u *storyUsecase) GetPublished(category string, level string) ([]model.Story, error) {
	return u.repo.GetPublished(category, level)
}

func (u *storyUsecase) GetPublishedBySlug(slug string) (*model.Story, error) {
	slug = strings.TrimSpace(slug)
	if slug == "" {
		return nil, fmt.Errorf("slug is required")
	}
	return u.repo.GetPublishedBySlug(slug)
}

func (u *storyUsecase) GetAll() ([]model.Story, error) {
	return u.repo.GetAll()
}

func (u *storyUsecase) Create(input CreateStoryInput) (*model.Story, error) {
	title := strings.TrimSpace(input.Title)
	titleTH := strings.TrimSpace(input.TitleTH)
	summary := strings.TrimSpace(input.Summary)
	summaryTH := strings.TrimSpace(input.SummaryTH)
	content := strings.TrimSpace(input.Content)
	contentTH := strings.TrimSpace(input.ContentTH)

	if title == "" || titleTH == "" || summary == "" || summaryTH == "" || content == "" || contentTH == "" {
		return nil, fmt.Errorf("title, title_th, summary, summary_th, content, and content_th are required")
	}

	slug := slugify(input.Slug)
	if slug == "" {
		slug = slugify(title)
	}
	if slug == "" {
		slug = "story-" + uuid.New().String()[:8]
	}

	level := strings.ToUpper(strings.TrimSpace(input.Level))
	if level == "" {
		level = "A2"
	}

	category := strings.ToLower(strings.TrimSpace(input.Category))
	if category == "" {
		category = "daily-life"
	}

	readingTime := input.ReadingTimeMinutes
	if readingTime <= 0 {
		readingTime = 3
	}

	isPublished := true
	if input.IsPublished != nil {
		isPublished = *input.IsPublished
	}

	vocabBytes, err := json.Marshal(sanitizeHighlights(input.VocabHighlights))
	if err != nil {
		return nil, fmt.Errorf("invalid vocab_highlights: %w", err)
	}

	now := time.Now().UTC()
	story := &model.Story{
		Slug:               slug,
		Title:              title,
		TitleTH:            titleTH,
		Summary:            summary,
		SummaryTH:          summaryTH,
		Content:            content,
		ContentTH:          contentTH,
		Level:              level,
		Category:           category,
		ReadingTimeMinutes: readingTime,
		VocabHighlights:    datatypes.JSON(vocabBytes),
		IsPublished:        isPublished,
		CreatedAt:          now,
		UpdatedAt:          now,
	}

	if err := u.repo.Create(story); err != nil {
		return nil, err
	}
	return story, nil
}

func (u *storyUsecase) Update(id uuid.UUID, input UpdateStoryInput) (*model.Story, error) {
	updates := map[string]interface{}{
		"updated_at": time.Now().UTC(),
	}

	if input.Slug != nil {
		s := slugify(*input.Slug)
		if s == "" {
			return nil, fmt.Errorf("slug cannot be empty")
		}
		updates["slug"] = s
	}
	if input.Title != nil {
		updates["title"] = strings.TrimSpace(*input.Title)
	}
	if input.TitleTH != nil {
		updates["title_th"] = strings.TrimSpace(*input.TitleTH)
	}
	if input.Summary != nil {
		updates["summary"] = strings.TrimSpace(*input.Summary)
	}
	if input.SummaryTH != nil {
		updates["summary_th"] = strings.TrimSpace(*input.SummaryTH)
	}
	if input.Content != nil {
		updates["content"] = strings.TrimSpace(*input.Content)
	}
	if input.ContentTH != nil {
		updates["content_th"] = strings.TrimSpace(*input.ContentTH)
	}
	if input.Level != nil {
		lvl := strings.ToUpper(strings.TrimSpace(*input.Level))
		if lvl != "" {
			updates["level"] = lvl
		}
	}
	if input.Category != nil {
		cat := strings.ToLower(strings.TrimSpace(*input.Category))
		if cat != "" {
			updates["category"] = cat
		}
	}
	if input.ReadingTimeMinutes != nil && *input.ReadingTimeMinutes > 0 {
		updates["reading_time_minutes"] = *input.ReadingTimeMinutes
	}
	if input.VocabHighlights != nil {
		vocabBytes, err := json.Marshal(sanitizeHighlights(*input.VocabHighlights))
		if err != nil {
			return nil, fmt.Errorf("invalid vocab_highlights: %w", err)
		}
		updates["vocab_highlights"] = datatypes.JSON(vocabBytes)
	}
	if input.IsPublished != nil {
		updates["is_published"] = *input.IsPublished
	}

	if err := u.repo.Update(id, updates); err != nil {
		return nil, err
	}
	return u.repo.GetByID(id)
}

func (u *storyUsecase) Delete(id uuid.UUID) error {
	return u.repo.Delete(id)
}
