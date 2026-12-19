package model

import (
	"time"

	"github.com/google/uuid"
)

type PushSubscription struct {
	ID        uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey;column:id" json:"id"`
	UserID    uuid.UUID `gorm:"type:uuid;not null;index;column:user_id" json:"user_id"`
	Endpoint  string    `gorm:"type:text;not null;uniqueIndex;column:endpoint" json:"endpoint"`
	P256dh    string    `gorm:"type:text;not null;column:p256dh" json:"p256dh"`
	Auth      string    `gorm:"type:text;not null;column:auth" json:"auth"`
	UserAgent string    `gorm:"type:text;not null;default:'';column:user_agent" json:"user_agent"`
	CreatedAt time.Time `gorm:"type:timestamptz;default:now();column:created_at" json:"created_at"`
	UpdatedAt time.Time `gorm:"type:timestamptz;default:now();column:updated_at" json:"updated_at"`
}

func (PushSubscription) TableName() string {
	return "push_subscriptions"
}

type PushReminderTarget struct {
	UserID        uuid.UUID `gorm:"column:user_id"`
	Endpoint      string    `gorm:"column:endpoint"`
	P256dh        string    `gorm:"column:p256dh"`
	Auth          string    `gorm:"column:auth"`
	DisplayName   string    `gorm:"column:display_name"`
	CurrentStreak int       `gorm:"column:current_streak"`
}

type PushPayload struct {
	Title string `json:"title"`
	Body  string `json:"body"`
	URL   string `json:"url"`
	Tag   string `json:"tag,omitempty"`
}
