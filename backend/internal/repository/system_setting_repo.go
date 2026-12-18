package repository

import (
	"kindee-vocab-backend/internal/model"

	"gorm.io/gorm"
)

type SystemSettingRepository interface {
	// Raw SQL GET
	GetPublicSettings() ([]model.SystemSetting, error)
	GetByKey(key string) (*model.SystemSetting, error)
}

type systemSettingRepository struct {
	db *gorm.DB
}

func NewSystemSettingRepository(db *gorm.DB) SystemSettingRepository {
	return &systemSettingRepository{db: db}
}

// GetPublicSettings uses Raw SQL and excludes sensitive keys (e.g. telegram credentials)
func (r *systemSettingRepository) GetPublicSettings() ([]model.SystemSetting, error) {
	sql := `
		SELECT key, value
		FROM system_settings
		WHERE key NOT IN ('telegram_notify_token', 'telegram_chat_id')
	`
	var settings []model.SystemSetting
	if err := r.db.Raw(sql).Scan(&settings).Error; err != nil {
		return nil, err
	}
	if settings == nil {
		settings = []model.SystemSetting{}
	}
	return settings, nil
}

// GetByKey uses Raw SQL (internal use, e.g. Telegram settings)
func (r *systemSettingRepository) GetByKey(key string) (*model.SystemSetting, error) {
	var setting model.SystemSetting
	sql := `SELECT key, value FROM system_settings WHERE key = ? LIMIT 1`
	tx := r.db.Raw(sql, key).Scan(&setting)
	if tx.Error != nil {
		return nil, tx.Error
	}
	if tx.RowsAffected == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return &setting, nil
}
