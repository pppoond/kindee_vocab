package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type GameSession struct {
	ID           uuid.UUID      `gorm:"type:uuid;default:uuid_generate_v4();primaryKey;column:id" json:"id"`
	UserID       uuid.UUID      `gorm:"type:uuid;not null;column:user_id" json:"user_id"`
	Mode         string         `gorm:"type:text;not null;default:'normal';column:mode" json:"mode"`
	Level        int            `gorm:"type:integer;not null;default:1;column:level" json:"level"`
	Result       string         `gorm:"type:text;not null;column:result" json:"result"`
	CorrectCount int            `gorm:"type:integer;not null;default:0;column:correct_count" json:"correct_count"`
	WrongCount   int            `gorm:"type:integer;not null;default:0;column:wrong_count" json:"wrong_count"`
	WrongWords   datatypes.JSON `gorm:"type:jsonb;default:'[]';column:wrong_words" json:"wrong_words"`
	PlayedAt     time.Time      `gorm:"type:timestamptz;default:now();not null;column:played_at" json:"played_at"`
}

func (GameSession) TableName() string {
	return "game_sessions"
}

type DailyStats struct {
	GamesPlayed  int `gorm:"column:games_played" json:"gamesPlayed"`
	BestLevel    int `gorm:"column:best_level" json:"bestLevel"`
	CorrectCount int `gorm:"column:correct_count" json:"correctCount"`
	WrongCount   int `gorm:"column:wrong_count" json:"wrongCount"`
}
