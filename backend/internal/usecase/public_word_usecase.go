package usecase

import (
	"kindee-vocab-backend/internal/model"
	"kindee-vocab-backend/internal/repository"
)

type PublicWordUsecase interface {
	GetTags() ([]model.PublicTag, error)
	GetWords(category string, hasV2V3 bool, cefrLevel string, limit int) ([]model.PublicWord, error)
}

type publicWordUsecase struct {
	repo repository.PublicWordRepository
}

func NewPublicWordUsecase(repo repository.PublicWordRepository) PublicWordUsecase {
	return &publicWordUsecase{repo: repo}
}

func (u *publicWordUsecase) GetTags() ([]model.PublicTag, error) {
	return u.repo.GetTags()
}

func (u *publicWordUsecase) GetWords(category string, hasV2V3 bool, cefrLevel string, limit int) ([]model.PublicWord, error) {
	return u.repo.GetWords(category, hasV2V3, cefrLevel, limit)
}
