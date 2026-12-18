package usecase

import (
	"fmt"
	"strings"

	"kindee-vocab-backend/internal/model"
	"kindee-vocab-backend/internal/repository"

	"github.com/google/uuid"
)

type CreateVocabularyInput struct {
	Word    string  `json:"word"`
	Type    *string `json:"type"`
	Meaning string  `json:"meaning"`
	V2      *string `json:"v2"`
	V3      *string `json:"v3"`
	Example *string `json:"example"`
}

type UpdateVocabularyInput struct {
	Word    string  `json:"word"`
	Type    *string `json:"type"`
	Meaning string  `json:"meaning"`
	V2      *string `json:"v2"`
	V3      *string `json:"v3"`
	Example *string `json:"example"`
}

type VocabularyUsecase interface {
	GetPaginated(filter model.VocabularyFilter) ([]model.Vocabulary, int64, error)
	GetAll(filter model.VocabularyFilter) ([]model.Vocabulary, error)
	Create(userID uuid.UUID, input CreateVocabularyInput) (*model.Vocabulary, error)
	Update(id, userID uuid.UUID, input UpdateVocabularyInput) (*model.Vocabulary, error)
	UpdateMemorized(id, userID uuid.UUID, memorized bool) error
	Delete(id, userID uuid.UUID) error
}

type vocabularyUsecase struct {
	repo repository.VocabularyRepository
}

func NewVocabularyUsecase(repo repository.VocabularyRepository) VocabularyUsecase {
	return &vocabularyUsecase{repo: repo}
}

func (u *vocabularyUsecase) GetPaginated(filter model.VocabularyFilter) ([]model.Vocabulary, int64, error) {
	return u.repo.GetPaginated(filter)
}

func (u *vocabularyUsecase) GetAll(filter model.VocabularyFilter) ([]model.Vocabulary, error) {
	return u.repo.GetAll(filter)
}

func (u *vocabularyUsecase) Create(userID uuid.UUID, input CreateVocabularyInput) (*model.Vocabulary, error) {
	word := strings.TrimSpace(input.Word)
	meaning := strings.TrimSpace(input.Meaning)
	if word == "" || meaning == "" {
		return nil, fmt.Errorf("word and meaning are required")
	}

	vocab := &model.Vocabulary{
		UserID:  userID,
		Word:    word,
		Type:    input.Type,
		Meaning: meaning,
		V2:      input.V2,
		V3:      input.V3,
		Example: input.Example,
	}

	if err := u.repo.Create(vocab); err != nil {
		return nil, err
	}
	return vocab, nil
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

func (u *vocabularyUsecase) Delete(id, userID uuid.UUID) error {
	return u.repo.Delete(id, userID)
}
