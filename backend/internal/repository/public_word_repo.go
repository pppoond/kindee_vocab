package repository

import (
	"fmt"
	"strings"

	"kindee-vocab-backend/internal/model"

	"gorm.io/gorm"
)

type PublicWordRepository interface {
	// Raw SQL GET
	GetTags() ([]model.PublicTag, error)
	GetWords(category string, hasV2V3 bool, cefrLevel string, limit int) ([]model.PublicWord, error)
}

type publicWordRepository struct {
	db *gorm.DB
}

func NewPublicWordRepository(db *gorm.DB) PublicWordRepository {
	return &publicWordRepository{db: db}
}

// GetTags uses Raw SQL
func (r *publicWordRepository) GetTags() ([]model.PublicTag, error) {
	sql := `SELECT name FROM public_tags ORDER BY name ASC`
	var tags []model.PublicTag
	if err := r.db.Raw(sql).Scan(&tags).Error; err != nil {
		return nil, err
	}
	if tags == nil {
		tags = []model.PublicTag{}
	}
	return tags, nil
}

// GetWords uses Raw SQL
func (r *publicWordRepository) GetWords(category string, hasV2V3 bool, cefrLevel string, limit int) ([]model.PublicWord, error) {
	var conditions []string
	var args []interface{}

	if strings.TrimSpace(category) != "" {
		conditions = append(conditions, "category = ?")
		args = append(args, strings.TrimSpace(category))
	}

	if hasV2V3 {
		conditions = append(conditions, "v2 IS NOT NULL AND v2 <> '' AND v3 IS NOT NULL AND v3 <> ''")
	}

	if strings.TrimSpace(cefrLevel) != "" && strings.ToLower(strings.TrimSpace(cefrLevel)) != "all" {
		conditions = append(conditions, "cefr_level = ?")
		args = append(args, strings.ToUpper(strings.TrimSpace(cefrLevel)))
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	limitClause := ""
	if limit > 0 {
		limitClause = "LIMIT ?"
		args = append(args, limit)
	}

	sql := fmt.Sprintf(`
		SELECT id, word, type, meaning, v2, v3, example, category, cefr_level
		FROM public_word_bank
		%s
		ORDER BY word ASC
		%s
	`, whereClause, limitClause)

	var words []model.PublicWord
	if err := r.db.Raw(sql, args...).Scan(&words).Error; err != nil {
		return nil, err
	}
	if words == nil {
		words = []model.PublicWord{}
	}
	return words, nil
}
