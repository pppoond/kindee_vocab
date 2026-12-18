package usecase

import (
	"kindee-vocab-backend/internal/repository"
)

type SystemSettingUsecase interface {
	GetPublicSettingsMap() (map[string]string, error)
}

type systemSettingUsecase struct {
	repo repository.SystemSettingRepository
}

func NewSystemSettingUsecase(repo repository.SystemSettingRepository) SystemSettingUsecase {
	return &systemSettingUsecase{repo: repo}
}

func (u *systemSettingUsecase) GetPublicSettingsMap() (map[string]string, error) {
	settings, err := u.repo.GetPublicSettings()
	if err != nil {
		return nil, err
	}
	res := make(map[string]string, len(settings))
	for _, s := range settings {
		res[s.Key] = s.Value
	}
	return res, nil
}
