package usecase

import (
	"fmt"
	"strings"
	"time"

	"kindee-vocab-backend/internal/model"
	"kindee-vocab-backend/internal/repository"

	"github.com/google/uuid"
)

type CreateVocabularyInput struct {
	Word      string  `json:"word"`
	Type      *string `json:"type"`
	Meaning   string  `json:"meaning"`
	V2        *string `json:"v2"`
	V3        *string `json:"v3"`
	Example   *string `json:"example"`
	CEFRLevel *string `json:"cefr_level"`
}

type UpdateVocabularyInput struct {
	Word    string  `json:"word"`
	Type    *string `json:"type"`
	Meaning string  `json:"meaning"`
	V2      *string `json:"v2"`
	V3      *string `json:"v3"`
	Example *string `json:"example"`
}

type BulkCreateResult struct {
	Added   int `json:"added"`
	Skipped int `json:"skipped"`
}

type VocabularyUsecase interface {
	GetPaginated(filter model.VocabularyFilter) ([]model.Vocabulary, int64, error)
	GetAll(filter model.VocabularyFilter) ([]model.Vocabulary, error)
	GetWeakOrDueWords(userID uuid.UUID, limit int) ([]model.Vocabulary, error)
	Create(userID uuid.UUID, input CreateVocabularyInput) (*model.Vocabulary, error)
	BulkCreate(userID uuid.UUID, items []CreateVocabularyInput) (*BulkCreateResult, error)
	Update(id, userID uuid.UUID, input UpdateVocabularyInput) (*model.Vocabulary, error)
	UpdateMemorized(id, userID uuid.UUID, memorized bool) error
	RecordReview(id, userID uuid.UUID, correct bool) (*model.Vocabulary, error)
	Delete(id, userID uuid.UUID) error
}

type vocabularyUsecase struct {
	repo            repository.VocabularyRepository
	userSettingRepo repository.UserSettingRepository
}

func NewVocabularyUsecase(repo repository.VocabularyRepository, userSettingRepo repository.UserSettingRepository) VocabularyUsecase {
	return &vocabularyUsecase{
		repo:            repo,
		userSettingRepo: userSettingRepo,
	}
}

func (u *vocabularyUsecase) GetPaginated(filter model.VocabularyFilter) ([]model.Vocabulary, int64, error) {
	return u.repo.GetPaginated(filter)
}

func (u *vocabularyUsecase) GetAll(filter model.VocabularyFilter) ([]model.Vocabulary, error) {
	return u.repo.GetAll(filter)
}

func (u *vocabularyUsecase) GetWeakOrDueWords(userID uuid.UUID, limit int) ([]model.Vocabulary, error) {
	return u.repo.GetWeakOrDueWords(userID, limit)
}

func (u *vocabularyUsecase) Create(userID uuid.UUID, input CreateVocabularyInput) (*model.Vocabulary, error) {
	word := strings.TrimSpace(input.Word)
	meaning := strings.TrimSpace(input.Meaning)
	if word == "" || meaning == "" {
		return nil, fmt.Errorf("word and meaning are required")
	}

	vocab := &model.Vocabulary{
		UserID:    userID,
		Word:      word,
		Type:      input.Type,
		Meaning:   meaning,
		V2:        input.V2,
		V3:        input.V3,
		Example:   input.Example,
		CEFRLevel: input.CEFRLevel,
	}

	if err := u.repo.Create(vocab); err != nil {
		return nil, err
	}
	return vocab, nil
}

func (u *vocabularyUsecase) BulkCreate(userID uuid.UUID, items []CreateVocabularyInput) (*BulkCreateResult, error) {
	if len(items) == 0 {
		return &BulkCreateResult{Added: 0, Skipped: 0}, nil
	}
	if len(items) > 100 {
		items = items[:100]
	}

	existing, err := u.repo.GetExistingLowerWords(userID)
	if err != nil {
		return nil, err
	}

	toInsert := make([]model.Vocabulary, 0, len(items))
	skipped := 0
	for _, item := range items {
		word := strings.TrimSpace(item.Word)
		meaning := strings.TrimSpace(item.Meaning)
		if word == "" || meaning == "" {
			skipped++
			continue
		}
		lw := strings.ToLower(word)
		if existing[lw] {
			skipped++
			continue
		}
		existing[lw] = true
		toInsert = append(toInsert, model.Vocabulary{
			UserID:    userID,
			Word:      word,
			Type:      item.Type,
			Meaning:   meaning,
			V2:        item.V2,
			V3:        item.V3,
			Example:   item.Example,
			CEFRLevel: item.CEFRLevel,
		})
	}

	if err := u.repo.BulkCreate(toInsert); err != nil {
		return nil, err
	}

	return &BulkCreateResult{
		Added:   len(toInsert),
		Skipped: skipped,
	}, nil
}

func (u *vocabularyUsecase) Update(id, userID uuid.UUID, input UpdateVocabularyInput) (*model.Vocabulary, error) {
	word := strings.TrimSpace(input.Word)
	meaning := strings.TrimSpace(input.Meaning)
	if word == "" || meaning == "" {
		return nil, fmt.Errorf("word and meaning are required")
	}

	updates := map[string]interface{}{
		"word":    word,
		"type":    input.Type,
		"meaning": meaning,
		"v2":      input.V2,
		"v3":      input.V3,
		"example": input.Example,
	}

	if err := u.repo.Update(id, userID, updates); err != nil {
		return nil, err
	}

	return u.repo.GetByID(id, userID)
}

func (u *vocabularyUsecase) UpdateMemorized(id, userID uuid.UUID, memorized bool) error {
	return u.repo.UpdateMemorized(id, userID, memorized)
}

func (u *vocabularyUsecase) RecordReview(id, userID uuid.UUID, correct bool) (*model.Vocabulary, error) {
	vocab, err := u.repo.RecordReviewResult(id, userID, correct)
	if err != nil {
		return nil, err
	}

	// Award XP & keep daily streak alive during SRS review
	if u.userSettingRepo != nil {
		xpGain := 2
		if correct {
			xpGain = 8
		}
		_, _ = u.userSettingRepo.AddXPAndUpdateStreak(userID, xpGain, time.Now().UTC())
	}

	return vocab, nil
}

func (u *vocabularyUsecase) Delete(id, userID uuid.UUID) error {
	return u.repo.Delete(id, userID)
}
