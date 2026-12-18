package repository

import (
	"kindee-vocab-backend/internal/model"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type BlogRepository interface {
	// Raw SQL GET
	GetPublished() ([]model.Blog, error)
	GetAll() ([]model.Blog, error)
	GetByID(id uuid.UUID) (*model.Blog, error)

	// GORM ORM Create / Update / Delete
	Create(blog *model.Blog) error
	Update(id uuid.UUID, updates map[string]interface{}) error
	Delete(id uuid.UUID) error
}

type blogRepository struct {
	db *gorm.DB
}

func NewBlogRepository(db *gorm.DB) BlogRepository {
	return &blogRepository{db: db}
}

// GetPublished uses Raw SQL
func (r *blogRepository) GetPublished() ([]model.Blog, error) {
	sql := `
		SELECT id, title, slug, summary, content, category, badge_color, cover_image_url,
		       is_published, is_pinned, created_by, published_at, created_at, updated_at
		FROM blogs
		WHERE is_published = true
		ORDER BY is_pinned DESC, published_at DESC
	`
	var blogs []model.Blog
	if err := r.db.Raw(sql).Scan(&blogs).Error; err != nil {
		return nil, err
	}
	if blogs == nil {
		blogs = []model.Blog{}
	}
	return blogs, nil
}

// GetAll uses Raw SQL (for admin backoffice)
func (r *blogRepository) GetAll() ([]model.Blog, error) {
	sql := `
		SELECT id, title, slug, summary, content, category, badge_color, cover_image_url,
		       is_published, is_pinned, created_by, published_at, created_at, updated_at
		FROM blogs
		ORDER BY created_at DESC
	`
	var blogs []model.Blog
	if err := r.db.Raw(sql).Scan(&blogs).Error; err != nil {
		return nil, err
	}
	if blogs == nil {
		blogs = []model.Blog{}
	}
	return blogs, nil
}

// GetByID uses Raw SQL
func (r *blogRepository) GetByID(id uuid.UUID) (*model.Blog, error) {
	var blog model.Blog
	sql := `
		SELECT id, title, slug, summary, content, category, badge_color, cover_image_url,
		       is_published, is_pinned, created_by, published_at, created_at, updated_at
		FROM blogs
		WHERE id = ?
		LIMIT 1
	`
	tx := r.db.Raw(sql, id).Scan(&blog)
	if tx.Error != nil {
		return nil, tx.Error
	}
	if tx.RowsAffected == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return &blog, nil
}

// Create uses GORM ORM
func (r *blogRepository) Create(blog *model.Blog) error {
	return r.db.Create(blog).Error
}

// Update uses GORM ORM
func (r *blogRepository) Update(id uuid.UUID, updates map[string]interface{}) error {
	tx := r.db.Model(&model.Blog{}).Where("id = ?", id).Updates(updates)
	if tx.Error != nil {
		return tx.Error
	}
	if tx.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// Delete uses GORM ORM
func (r *blogRepository) Delete(id uuid.UUID) error {
	tx := r.db.Where("id = ?", id).Delete(&model.Blog{})
	if tx.Error != nil {
		return tx.Error
	}
	if tx.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
