package usecase

import (
	"errors"
	"fmt"
	"strings"

	"kindee-vocab-backend/internal/model"
	"kindee-vocab-backend/internal/repository"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UpdateProfileInput struct {
	DisplayName       string `json:"display_name"`
	AvatarID          string `json:"avatar_id"`
	ShowOnLeaderboard *bool  `json:"show_on_leaderboard"`
}

type UserSettingUsecase interface {
	GetByUserID(userID uuid.UUID) (*model.UserSetting, error)
	UpdateSortOrder(userID uuid.UUID, sortOrder string) error
	GetProfile(userID uuid.UUID) (*model.UserProfile, error)
	UpdateProfile(userID uuid.UUID, input UpdateProfileInput) (*model.UserProfile, error)
	GetWeeklyLeaderboard(limit int) ([]model.LeaderboardEntry, error)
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
				UserID:            userID,
				Role:              "user",
				WordSortOrder:     "newest",
				AvatarID:          "knight",
				ShowOnLeaderboard: true,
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

func (u *userSettingUsecase) GetProfile(userID uuid.UUID) (*model.UserProfile, error) {
	setting, err := u.GetByUserID(userID)
	if err != nil {
		return nil, err
	}

	level, floorXP, nextXP := model.CalculateLevel(setting.XP)
	avatars := model.GetAvatarCatalog(level)

	displayName := ""
	if setting.DisplayName != nil {
		displayName = *setting.DisplayName
	}
	avatarID := setting.AvatarID
	if avatarID == "" {
		avatarID = "knight"
	}

	return &model.UserProfile{
		UserID:            userID.String(),
		DisplayName:       displayName,
		AvatarID:          avatarID,
		ShowOnLeaderboard: setting.ShowOnLeaderboard,
		XP:                setting.XP,
		Level:             level,
		CurrentLevelXP:    floorXP,
		NextLevelXP:       nextXP,
		CurrentStreak:     setting.CurrentStreak,
		LongestStreak:     setting.LongestStreak,
		Avatars:           avatars,
	}, nil
}

func (u *userSettingUsecase) UpdateProfile(userID uuid.UUID, input UpdateProfileInput) (*model.UserProfile, error) {
	current, err := u.GetProfile(userID)
	if err != nil {
		return nil, err
	}

	name := strings.TrimSpace(input.DisplayName)
	if len([]rune(name)) > 30 {
		return nil, fmt.Errorf("display name must be 30 characters or less")
	}

	avatarID := strings.TrimSpace(input.AvatarID)
	if avatarID == "" {
		avatarID = current.AvatarID
	}

	// Verify avatar exists and is unlocked for this user's level
	valid := false
	for _, av := range current.Avatars {
		if av.ID == avatarID {
			if !av.Unlocked {
				return nil, fmt.Errorf("avatar '%s' requires Level %d", av.Name, av.RequiredLevel)
			}
			valid = true
			break
		}
	}
	if !valid {
		return nil, fmt.Errorf("invalid avatar_id: %s", avatarID)
	}

	showOnLB := current.ShowOnLeaderboard
	if input.ShowOnLeaderboard != nil {
		showOnLB = *input.ShowOnLeaderboard
	}

	var namePtr *string
	if name != "" {
		namePtr = &name
	}

	if err := u.repo.UpsertProfile(userID, namePtr, avatarID, showOnLB); err != nil {
		return nil, err
	}

	return u.GetProfile(userID)
}

func (u *userSettingUsecase) GetWeeklyLeaderboard(limit int) ([]model.LeaderboardEntry, error) {
	return u.repo.GetWeeklyLeaderboard(limit)
}
