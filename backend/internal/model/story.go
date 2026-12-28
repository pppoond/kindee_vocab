package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type VocabHighlight struct {
	Word    string `json:"word"`
	Type    string `json:"type"`
	Meaning string `json:"meaning"`
	Example string `json:"example"`
}

type Story struct {
	ID                 uuid.UUID      `gorm:"type:uuid;default:uuid_generate_v4();primaryKey;column:id" json:"id"`
	Slug               string         `gorm:"type:text;uniqueIndex;not null;column:slug" json:"slug"`
	Title              string         `gorm:"type:text;not null;column:title" json:"title"`
	TitleTH            string         `gorm:"type:text;not null;column:title_th" json:"title_th"`
	Summary            string         `gorm:"type:text;not null;column:summary" json:"summary"`
	SummaryTH          string         `gorm:"type:text;not null;column:summary_th" json:"summary_th"`
	Content            string         `gorm:"type:text;not null;column:content" json:"content"`
	ContentTH          string         `gorm:"type:text;not null;column:content_th" json:"content_th"`
	Level              string         `gorm:"type:text;not null;default:'A2';column:level" json:"level"`
	Category           string         `gorm:"type:text;not null;default:'daily-life';column:category" json:"category"`
	ReadingTimeMinutes int            `gorm:"type:integer;not null;default:3;column:reading_time_minutes" json:"reading_time_minutes"`
	VocabHighlights    datatypes.JSON `gorm:"type:jsonb;not null;default:'[]';column:vocab_highlights" json:"vocab_highlights"`
	IsPublished        bool           `gorm:"type:boolean;not null;default:true;column:is_published" json:"is_published"`
	CreatedAt          time.Time      `gorm:"type:timestamptz;default:now();not null;column:created_at" json:"created_at"`
	UpdatedAt          time.Time      `gorm:"type:timestamptz;default:now();not null;column:updated_at" json:"updated_at"`
}

func (Story) TableName() string {
	return "stories"
}
