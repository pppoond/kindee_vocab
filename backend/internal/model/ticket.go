package model

import (
	"time"

	"github.com/google/uuid"
)

type Ticket struct {
	ID          uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey;column:id" json:"id"`
	UserID      uuid.UUID `gorm:"type:uuid;not null;column:user_id" json:"user_id"`
	Type        string    `gorm:"type:text;not null;column:type" json:"type"`
	Title       string    `gorm:"type:text;not null;column:title" json:"title"`
	Description string    `gorm:"type:text;not null;column:description" json:"description"`
	ImageURL    *string   `gorm:"type:text;column:image_url" json:"image_url"`
	Status      string    `gorm:"type:text;default:'open';column:status" json:"status"`
	CreatedAt   time.Time `gorm:"type:timestamptz;default:now();column:created_at" json:"created_at"`
}

func (Ticket) TableName() string {
	return "tickets"
}
