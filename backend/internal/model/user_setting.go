package model

import (
	"time"

	"github.com/google/uuid"
)

type UserSetting struct {
	ID            uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey;column:id" json:"id"`
	UserID        uuid.UUID `gorm:"type:uuid;not null;uniqueIndex;column:user_id" json:"user_id"`
	Role          string    `gorm:"type:text;not null;default:'user';column:role" json:"role"`
	WordSortOrder string    `gorm:"type:text;default:'newest';column:word_sort_order" json:"word_sort_order"`
	CreatedAt     time.Time `gorm:"type:timestamptz;default:now();column:created_at" json:"created_at"`
	UpdatedAt     time.Time `gorm:"type:timestamptz;default:now();column:updated_at" json:"updated_at"`
}

func (UserSetting) TableName() string {
	return "user_settings"
}
