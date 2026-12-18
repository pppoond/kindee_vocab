package repository

import (
	"time"

	"kindee-vocab-backend/internal/model"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type UserSettingRepository interface {
	// Raw SQL GET
	GetByUserID(userID uuid.UUID) (*model.UserSetting, error)

	// GORM ORM Create / Update (Upsert)
	UpsertSortOrder(userID uuid.UUID, sortOrder string) error
}

type userSettingRepository struct {
	db *gorm.DB
}

func NewUserSettingRepository(db *gorm.DB) UserSettingRepository {
	return &userSettingRepository{db: db}
}

// GetByUserID uses Raw SQL
func (r *userSettingRepository) GetByUserID(userID uuid.UUID) (*model.UserSetting, error) {
	var setting model.UserSetting
	sql := `
		SELECT id, user_id, role, word_sort_order, created_at, updated_at
		FROM user_settings
		WHERE user_id = ?
		LIMIT 1
	`
	tx := r.db.Raw(sql, userID).Scan(&setting)
	if tx.Error != nil {
		return nil, tx.Error
	}
	if tx.RowsAffected == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return &setting, nil
}

// UpsertSortOrder uses GORM ORM (Create with OnConflict DoUpdates)
func (r *userSettingRepository) UpsertSortOrder(userID uuid.UUID, sortOrder string) error {
	now := time.Now().UTC()
	setting := model.UserSetting{
		UserID:        userID,
		Role:          "user",
		WordSortOrder: sortOrder,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	return r.db.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "user_id"}},
		DoUpdates: clause.Assignments(map[string]interface{}{
			"word_sort_order": sortOrder,
			"updated_at":      now,
		}),
	}).Create(&setting).Error
}
