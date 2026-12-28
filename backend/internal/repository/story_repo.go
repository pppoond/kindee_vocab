package repository

import (
	"strings"

	"kindee-vocab-backend/internal/model"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type StoryRepository interface {
	// Raw SQL GET
	GetPublished(category string, level string) ([]model.Story, error)
	GetPublishedBySlug(slug string) (*model.Story, error)
	GetAll() ([]model.Story, error)
	GetByID(id uuid.UUID) (*model.Story, error)

	// GORM ORM Create / Update / Delete
	Create(story *model.Story) error
	Update(id uuid.UUID, updates map[string]interface{}) error
	Delete(id uuid.UUID) error
}

type storyRepository struct {
	db *gorm.DB
}

func NewStoryRepository(db *gorm.DB) StoryRepository {
	return &storyRepository{db: db}
}

const storySelectCols = `
	id, slug, title, title_th, summary, summary_th,
	content, content_th, level, category,
	reading_time_minutes, vocab_highlights, is_published,
	created_at, updated_at
`

// GetPublished uses Raw SQL
func (r *storyRepository) GetPublished(category string, level string) ([]model.Story, error) {
	conditions := []string{"is_published = true"}
	args := []interface{}{}

	if cat := strings.TrimSpace(category); cat != "" && cat != "all" {
		conditions = append(conditions, "LOWER(category) = LOWER(?)")
		args = append(args, cat)
	}
	if lvl := strings.TrimSpace(level); lvl != "" && lvl != "all" {
		conditions = append(conditions, "UPPER(level) = UPPER(?)")
		args = append(args, lvl)
	}

	sql := "SELECT " + storySelectCols + " FROM stories WHERE " + strings.Join(conditions, " AND ") + " ORDER BY created_at DESC"

	var stories []model.Story
	if err := r.db.Raw(sql, args...).Scan(&stories).Error; err != nil {
		return nil, err
	}
	if stories == nil {
		stories = []model.Story{}
	}
	return stories, nil
}

// GetPublishedBySlug uses Raw SQL
func (r *storyRepository) GetPublishedBySlug(slug string) (*model.Story, error) {
	var story model.Story
	sql := "SELECT " + storySelectCols + " FROM stories WHERE slug = ? AND is_published = true LIMIT 1"
	tx := r.db.Raw(sql, slug).Scan(&story)
	if tx.Error != nil {
		return nil, tx.Error
	}
	if tx.RowsAffected == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return &story, nil
}

// GetAll uses Raw SQL (for admin backoffice)
func (r *storyRepository) GetAll() ([]model.Story, error) {
	sql := "SELECT " + storySelectCols + " FROM stories ORDER BY created_at DESC"
	var stories []model.Story
	if err := r.db.Raw(sql).Scan(&stories).Error; err != nil {
		return nil, err
	}
	if stories == nil {
		stories = []model.Story{}
	}
	return stories, nil
}

// GetByID uses Raw SQL
func (r *storyRepository) GetByID(id uuid.UUID) (*model.Story, error) {
	var story model.Story
	sql := "SELECT " + storySelectCols + " FROM stories WHERE id = ? LIMIT 1"
	tx := r.db.Raw(sql, id).Scan(&story)
	if tx.Error != nil {
		return nil, tx.Error
	}
	if tx.RowsAffected == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return &story, nil
}

// Create uses GORM ORM
func (r *storyRepository) Create(story *model.Story) error {
	return r.db.Create(story).Error
}

// Update uses GORM ORM
func (r *storyRepository) Update(id uuid.UUID, updates map[string]interface{}) error {
	tx := r.db.Model(&model.Story{}).Where("id = ?", id).Updates(updates)
	if tx.Error != nil {
		return tx.Error
	}
	if tx.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// Delete uses GORM ORM
func (r *storyRepository) Delete(id uuid.UUID) error {
	tx := r.db.Where("id = ?", id).Delete(&model.Story{})
	if tx.Error != nil {
		return tx.Error
	}
	if tx.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
