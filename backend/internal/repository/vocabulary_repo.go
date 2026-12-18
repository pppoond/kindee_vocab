package repository

import (
	"fmt"
	"strings"

	"kindee-vocab-backend/internal/model"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type VocabularyRepository interface {
	// Raw SQL GET queries
	GetPaginated(filter model.VocabularyFilter) ([]model.Vocabulary, int64, error)
	GetAll(filter model.VocabularyFilter) ([]model.Vocabulary, error)
	GetByID(id, userID uuid.UUID) (*model.Vocabulary, error)

	// GORM ORM Create / Update / Delete
	Create(vocab *model.Vocabulary) error
	Update(id, userID uuid.UUID, updates map[string]interface{}) error
	UpdateMemorized(id, userID uuid.UUID, memorized bool) error
	Delete(id, userID uuid.UUID) error
}

type vocabularyRepository struct {
	db *gorm.DB
}

func NewVocabularyRepository(db *gorm.DB) VocabularyRepository {
	return &vocabularyRepository{db: db}
}

func buildVocabWhereClause(filter model.VocabularyFilter) (string, []interface{}) {
	conditions := []string{"user_id = ?"}
	args := []interface{}{filter.UserID}

	if strings.TrimSpace(filter.Search) != "" {
		searchPattern := "%" + strings.TrimSpace(filter.Search) + "%"
		conditions = append(conditions, "(word ILIKE ? OR meaning ILIKE ?)")
		args = append(args, searchPattern, searchPattern)
	}

	if filter.Type != "" && filter.Type != "all" {
		conditions = append(conditions, "type = ?")
		args = append(args, filter.Type)
	}

	switch filter.Memorized {
	case "yes", "true":
		conditions = append(conditions, "memorized = true")
	case "no", "false":
		conditions = append(conditions, "memorized = false")
	}

	if filter.HasV2V3 {
		conditions = append(conditions, "v2 IS NOT NULL AND v2 <> '' AND v3 IS NOT NULL AND v3 <> ''")
	}

	return strings.Join(conditions, " AND "), args
}

func buildVocabOrderBy(sort string) string {
	switch sort {
	case "a-z":
		return "word ASC"
	case "z-a":
		return "word DESC"
	case "oldest":
		return "created_at ASC"
	default:
		return "created_at DESC"
	}
}

// GetPaginated uses Raw SQL for SELECT & COUNT
func (r *vocabularyRepository) GetPaginated(filter model.VocabularyFilter) ([]model.Vocabulary, int64, error) {
	whereClause, args := buildVocabWhereClause(filter)
	orderBy := buildVocabOrderBy(filter.Sort)

	var total int64
	countSQL := fmt.Sprintf("SELECT COUNT(*) FROM vocabularies WHERE %s", whereClause)
	if err := r.db.Raw(countSQL, args...).Scan(&total).Error; err != nil {
		return nil, 0, err
	}

	page := filter.Page
	if page < 1 {
		page = 1
	}
	pageSize := filter.PageSize
	if pageSize < 1 {
		pageSize = 25
	}
	offset := (page - 1) * pageSize

	dataSQL := fmt.Sprintf(`
		SELECT id, user_id, word, type, meaning, v2, v3, example, memorized, created_at
		FROM vocabularies
		WHERE %s
		ORDER BY %s
		LIMIT ? OFFSET ?
	`, whereClause, orderBy)

	dataArgs := append(append([]interface{}{}, args...), pageSize, offset)

	var vocabs []model.Vocabulary
	if err := r.db.Raw(dataSQL, dataArgs...).Scan(&vocabs).Error; err != nil {
		return nil, 0, err
	}
	if vocabs == nil {
		vocabs = []model.Vocabulary{}
	}

	return vocabs, total, nil
}

// GetAll uses Raw SQL to fetch all matching vocabularies for games / verb3 / quick lookups
func (r *vocabularyRepository) GetAll(filter model.VocabularyFilter) ([]model.Vocabulary, error) {
	whereClause, args := buildVocabWhereClause(filter)
	orderBy := buildVocabOrderBy(filter.Sort)

	sql := fmt.Sprintf(`
		SELECT id, user_id, word, type, meaning, v2, v3, example, memorized, created_at
		FROM vocabularies
		WHERE %s
		ORDER BY %s
	`, whereClause, orderBy)

	var vocabs []model.Vocabulary
	if err := r.db.Raw(sql, args...).Scan(&vocabs).Error; err != nil {
		return nil, err
	}
	if vocabs == nil {
		vocabs = []model.Vocabulary{}
	}
	return vocabs, nil
}

// GetByID uses Raw SQL
func (r *vocabularyRepository) GetByID(id, userID uuid.UUID) (*model.Vocabulary, error) {
	var vocab model.Vocabulary
	sql := `
		SELECT id, user_id, word, type, meaning, v2, v3, example, memorized, created_at
		FROM vocabularies
		WHERE id = ? AND user_id = ?
		LIMIT 1
	`
	tx := r.db.Raw(sql, id, userID).Scan(&vocab)
	if tx.Error != nil {
		return nil, tx.Error
	}
	if tx.RowsAffected == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return &vocab, nil
}

// Create uses GORM ORM
func (r *vocabularyRepository) Create(vocab *model.Vocabulary) error {
	return r.db.Create(vocab).Error
}

// Update uses GORM ORM
func (r *vocabularyRepository) Update(id, userID uuid.UUID, updates map[string]interface{}) error {
	tx := r.db.Model(&model.Vocabulary{}).
		Where("id = ? AND user_id = ?", id, userID).
		Updates(updates)
	if tx.Error != nil {
		return tx.Error
	}
	if tx.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// UpdateMemorized uses GORM ORM
func (r *vocabularyRepository) UpdateMemorized(id, userID uuid.UUID, memorized bool) error {
	tx := r.db.Model(&model.Vocabulary{}).
		Where("id = ? AND user_id = ?", id, userID).
		Update("memorized", memorized)
	if tx.Error != nil {
		return tx.Error
	}
	if tx.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// Delete uses GORM ORM
func (r *vocabularyRepository) Delete(id, userID uuid.UUID) error {
	tx := r.db.Where("id = ? AND user_id = ?", id, userID).Delete(&model.Vocabulary{})
	if tx.Error != nil {
		return tx.Error
	}
	if tx.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
