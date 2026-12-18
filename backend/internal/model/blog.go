package model

import (
	"time"

	"github.com/google/uuid"
)

type Blog struct {
	ID            uuid.UUID  `gorm:"type:uuid;default:uuid_generate_v4();primaryKey;column:id" json:"id"`
	Title         string     `gorm:"type:text;not null;column:title" json:"title"`
	Slug          *string    `gorm:"type:text;column:slug" json:"slug,omitempty"`
	Summary       string     `gorm:"type:text;not null;column:summary" json:"summary"`
	Content       string     `gorm:"type:text;not null;column:content" json:"content"`
	Category      string     `gorm:"type:text;default:'update';column:category" json:"category"`
	BadgeColor    string     `gorm:"type:text;default:'amber';column:badge_color" json:"badge_color"`
	CoverImageURL *string    `gorm:"type:text;column:cover_image_url" json:"cover_image_url,omitempty"`
	IsPublished   bool       `gorm:"type:boolean;default:true;column:is_published" json:"is_published"`
	IsPinned      bool       `gorm:"type:boolean;default:false;column:is_pinned" json:"is_pinned"`
	CreatedBy     *uuid.UUID `gorm:"type:uuid;column:created_by" json:"created_by,omitempty"`
	PublishedAt   *time.Time `gorm:"type:timestamptz;default:now();column:published_at" json:"published_at"`
	CreatedAt     time.Time  `gorm:"type:timestamptz;default:now();not null;column:created_at" json:"created_at"`
	UpdatedAt     time.Time  `gorm:"type:timestamptz;default:now();not null;column:updated_at" json:"updated_at"`
}

func (Blog) TableName() string {
	return "blogs"
}
