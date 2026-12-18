package repository

import (
	"kindee-vocab-backend/internal/model"

	"gorm.io/gorm"
)

type BannerRepository interface {
	// Raw SQL GET
	GetActiveByPosition(position string) ([]model.Banner, error)
}

type bannerRepository struct {
	db *gorm.DB
}

func NewBannerRepository(db *gorm.DB) BannerRepository {
	return &bannerRepository{db: db}
}

// GetActiveByPosition uses Raw SQL
func (r *bannerRepository) GetActiveByPosition(position string) ([]model.Banner, error) {
	sql := `
		SELECT id, title, image_url, link_url, position, is_active
		FROM banners
		WHERE position = ? AND is_active = true
	`
	var banners []model.Banner
	if err := r.db.Raw(sql, position).Scan(&banners).Error; err != nil {
		return nil, err
	}
	if banners == nil {
		banners = []model.Banner{}
	}
	return banners, nil
}
