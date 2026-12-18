package usecase

import (
	"kindee-vocab-backend/internal/model"
	"kindee-vocab-backend/internal/repository"
)

type BannerUsecase interface {
	GetActiveByPosition(position string) ([]model.Banner, error)
}

type bannerUsecase struct {
	repo repository.BannerRepository
}

func NewBannerUsecase(repo repository.BannerRepository) BannerUsecase {
	return &bannerUsecase{repo: repo}
}

func (u *bannerUsecase) GetActiveByPosition(position string) ([]model.Banner, error) {
	return u.repo.GetActiveByPosition(position)
}
