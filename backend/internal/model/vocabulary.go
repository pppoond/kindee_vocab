package model

import (
	"time"

	"github.com/google/uuid"
)

type Vocabulary struct {
	ID             uuid.UUID  `gorm:"type:uuid;default:uuid_generate_v4();primaryKey;column:id" json:"id"`
	UserID         uuid.UUID  `gorm:"type:uuid;not null;column:user_id" json:"user_id"`
	Word           string     `gorm:"type:text;not null;column:word" json:"word"`
	Type           *string    `gorm:"type:text;column:type" json:"type"`
	Meaning        string     `gorm:"type:text;not null;column:meaning" json:"meaning"`
	V2             *string    `gorm:"type:text;column:v2" json:"v2"`
	V3             *string    `gorm:"type:text;column:v3" json:"v3"`
	Example        *string    `gorm:"type:text;column:example" json:"example"`
	CEFRLevel      *string    `gorm:"type:text;column:cefr_level" json:"cefr_level"`
	Memorized      bool       `gorm:"type:boolean;default:false;column:memorized" json:"memorized"`
	CorrectStreak  int        `gorm:"type:integer;not null;default:0;column:correct_streak" json:"correct_streak"`
	WrongCount     int        `gorm:"type:integer;not null;default:0;column:wrong_count" json:"wrong_count"`
	NextReviewAt   *time.Time `gorm:"type:timestamptz;column:next_review_at" json:"next_review_at"`
	LastReviewedAt *time.Time `gorm:"type:timestamptz;column:last_reviewed_at" json:"last_reviewed_at"`
	CreatedAt      time.Time  `gorm:"type:timestamptz;default:now();not null;column:created_at" json:"created_at"`
}

func (Vocabulary) TableName() string {
	return "vocabularies"
}

type VocabularyFilter struct {
	UserID    uuid.UUID
	Search    string
	Type      string
	Memorized string // "all", "yes", "no"
	Sort      string // "newest", "oldest", "a-z", "z-a"
	HasV2V3   bool
	Page      int
	PageSize  int
}
