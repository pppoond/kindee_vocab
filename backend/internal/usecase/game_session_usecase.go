package usecase

import (
	"encoding/json"
	"time"

	"kindee-vocab-backend/internal/model"
	"kindee-vocab-backend/internal/repository"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type CreateGameSessionInput struct {
	Mode         string      `json:"mode"`
	Level        int         `json:"level"`
	Result       string      `json:"result"`
	CorrectCount int         `json:"correct_count"`
	WrongCount   int         `json:"wrong_count"`
	WrongWords   interface{} `json:"wrong_words"`
}

type UpdateGameSessionInput struct {
	Level        int         `json:"level"`
	Result       string      `json:"result"`
	CorrectCount int         `json:"correct_count"`
	WrongCount   int         `json:"wrong_count"`
	WrongWords   interface{} `json:"wrong_words"`
}

type GameSessionUsecase interface {
	GetDailyStats(userID uuid.UUID, since time.Time) (*model.DailyStats, error)
	Create(userID uuid.UUID, input CreateGameSessionInput) (*model.GameSession, error)
	Update(id, userID uuid.UUID, input UpdateGameSessionInput) error
}

type gameSessionUsecase struct {
	repo            repository.GameSessionRepository
	userSettingRepo repository.UserSettingRepository
	vocabRepo       repository.VocabularyRepository
}

func NewGameSessionUsecase(
	repo repository.GameSessionRepository,
	userSettingRepo repository.UserSettingRepository,
	vocabRepo repository.VocabularyRepository,
) GameSessionUsecase {
	return &gameSessionUsecase{
		repo:            repo,
		userSettingRepo: userSettingRepo,
		vocabRepo:       vocabRepo,
	}
}

func (u *gameSessionUsecase) GetDailyStats(userID uuid.UUID, since time.Time) (*model.DailyStats, error) {
	return u.repo.GetDailyStats(userID, since)
}

func marshalWrongWords(raw interface{}) datatypes.JSON {
	if raw == nil {
		return datatypes.JSON([]byte("[]"))
	}
	b, err := json.Marshal(raw)
	if err != nil {
		return datatypes.JSON([]byte("[]"))
	}
	return datatypes.JSON(b)
}

func extractWrongWordStrings(raw interface{}) []string {
	if raw == nil {
		return nil
	}
	b, err := json.Marshal(raw)
	if err != nil {
		return nil
	}
	var strs []string
	if err := json.Unmarshal(b, &strs); err == nil {
		return strs
	}
	return nil
}

func computeXP(correctCount int, result string) int {
	xp := correctCount * 10
	if result == "won" {
		xp += 30
	} else if correctCount > 0 {
		xp += 10
	}
	return xp
}

func (u *gameSessionUsecase) Create(userID uuid.UUID, input CreateGameSessionInput) (*model.GameSession, error) {
	mode := input.Mode
	if mode == "" {
		mode = "normal"
	}
	level := input.Level
	if level < 1 {
		level = 1
	}

	now := time.Now().UTC()
	session := &model.GameSession{
		UserID:       userID,
		Mode:         mode,
		Level:        level,
		Result:       input.Result,
		CorrectCount: input.CorrectCount,
		WrongCount:   input.WrongCount,
		WrongWords:   marshalWrongWords(input.WrongWords),
		PlayedAt:     now,
	}

	if err := u.repo.Create(session); err != nil {
		return nil, err
	}

	// Award XP & update daily streak (non-fatal if it fails)
	if u.userSettingRepo != nil && input.Result != "playing" {
		xpGain := computeXP(input.CorrectCount, input.Result)
		if xpGain > 0 {
			_, _ = u.userSettingRepo.AddXPAndUpdateStreak(userID, xpGain, now)
		}
	}

	// Feed wrong words into SRS queue
	if u.vocabRepo != nil {
		if wrongList := extractWrongWordStrings(input.WrongWords); len(wrongList) > 0 {
			_ = u.vocabRepo.IncrementWrongCountByWords(userID, wrongList)
		}
	}

	return session, nil
}

func (u *gameSessionUsecase) Update(id, userID uuid.UUID, input UpdateGameSessionInput) error {
	updates := map[string]interface{}{
		"level":         input.Level,
		"result":        input.Result,
		"correct_count": input.CorrectCount,
		"wrong_count":   input.WrongCount,
		"wrong_words":   marshalWrongWords(input.WrongWords),
	}
	if err := u.repo.Update(id, userID, updates); err != nil {
		return err
	}

	if u.userSettingRepo != nil && input.Result != "playing" {
		xpGain := computeXP(input.CorrectCount, input.Result)
		if xpGain > 0 {
			_, _ = u.userSettingRepo.AddXPAndUpdateStreak(userID, xpGain, time.Now().UTC())
		}
	}

	if u.vocabRepo != nil && input.Result != "playing" {
		if wrongList := extractWrongWordStrings(input.WrongWords); len(wrongList) > 0 {
			_ = u.vocabRepo.IncrementWrongCountByWords(userID, wrongList)
		}
	}

	return nil
}
