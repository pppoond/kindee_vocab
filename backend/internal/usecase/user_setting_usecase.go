package usecase

import (
	"errors"
	"fmt"

	"kindee-vocab-backend/internal/model"
	"kindee-vocab-backend/internal/repository"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UserSettingUsecase interface {
	GetByUserID(userID uuid.UUID) (*model.UserSetting, error)
	UpdateSortOrder(userID uuid.UUID, sortOrder string) error
}

type userSettingUsecase struct {
	repo repository.UserSettingRepository
}

func NewUserSettingUsecase(repo repository.UserSettingRepository) UserSettingUsecase {
	return &userSettingUsecase{repo: repo}
}

func (u *userSettingUsecase) GetByUserID(userID uuid.UUID) (*model.UserSetting, error) {
	setting, err := u.repo.GetByUserID(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &model.UserSetting{
				UserID:        userID,
				Role:          "user",
				WordSortOrder: "newest",
			}, nil
		}
		return nil, err
	}
	return setting, nil
}

func (u *userSettingUsecase) UpdateSortOrder(userID uuid.UUID, sortOrder string) error {
	switch sortOrder {
	case "a-z", "z-a", "newest", "oldest":
		return u.repo.UpsertSortOrder(userID, sortOrder)
	default:
		return fmt.Errorf("invalid sort order: %s", sortOrder)
	}
}
