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
	repo repository.GameSessionRepository
}

func NewGameSessionUsecase(repo repository.GameSessionRepository) GameSessionUsecase {
	return &gameSessionUsecase{repo: repo}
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

func (u *gameSessionUsecase) Create(userID uuid.UUID, input CreateGameSessionInput) (*model.GameSession, error) {
	mode := input.Mode
	if mode == "" {
		mode = "normal"
	}
	level := input.Level
	if level < 1 {
		level = 1
	}

	session := &model.GameSession{
		UserID:       userID,
		Mode:         mode,
		Level:        level,
		Result:       input.Result,
		CorrectCount: input.CorrectCount,
		WrongCount:   input.WrongCount,
		WrongWords:   marshalWrongWords(input.WrongWords),
		PlayedAt:     time.Now().UTC(),
	}

	if err := u.repo.Create(session); err != nil {
		return nil, err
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
	return u.repo.Update(id, userID, updates)
}
