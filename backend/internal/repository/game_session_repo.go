package repository

import (
	"time"

	"kindee-vocab-backend/internal/model"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type GameSessionRepository interface {
	// Raw SQL GET
	GetDailyStats(userID uuid.UUID, since time.Time) (*model.DailyStats, error)

	// GORM ORM Create / Update
	Create(session *model.GameSession) error
	Update(id, userID uuid.UUID, updates map[string]interface{}) error
}

type gameSessionRepository struct {
	db *gorm.DB
}

func NewGameSessionRepository(db *gorm.DB) GameSessionRepository {
	return &gameSessionRepository{db: db}
}

// GetDailyStats aggregates daily game stats using Raw SQL
func (r *gameSessionRepository) GetDailyStats(userID uuid.UUID, since time.Time) (*model.DailyStats, error) {
	var stats model.DailyStats
	sql := `
		SELECT
			COUNT(*)::int AS games_played,
			COALESCE(MAX(level), 0)::int AS best_level,
			COALESCE(SUM(correct_count), 0)::int AS correct_count,
			COALESCE(SUM(wrong_count), 0)::int AS wrong_count
		FROM game_sessions
		WHERE user_id = ? AND played_at >= ?
	`
	if err := r.db.Raw(sql, userID, since).Scan(&stats).Error; err != nil {
		return nil, err
	}
	return &stats, nil
}

// Create uses GORM ORM
func (r *gameSessionRepository) Create(session *model.GameSession) error {
	return r.db.Create(session).Error
}

// Update uses GORM ORM
func (r *gameSessionRepository) Update(id, userID uuid.UUID, updates map[string]interface{}) error {
	tx := r.db.Model(&model.GameSession{}).
		Where("id = ? AND user_id = ?", id, userID).
		Updates(updates)
	if tx.Error != nil {
		return tx.Error
	}
	if tx.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
