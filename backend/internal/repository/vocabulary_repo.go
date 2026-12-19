package repository

import (
	"fmt"
	"strings"
	"time"

	"kindee-vocab-backend/internal/model"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type VocabularyRepository interface {
	// Raw SQL GET queries
	GetPaginated(filter model.VocabularyFilter) ([]model.Vocabulary, int64, error)
	GetAll(filter model.VocabularyFilter) ([]model.Vocabulary, error)
	GetByID(id, userID uuid.UUID) (*model.Vocabulary, error)
	GetExistingLowerWords(userID uuid.UUID) (map[string]bool, error)
	GetWeakOrDueWords(userID uuid.UUID, limit int) ([]model.Vocabulary, error)

	// GORM ORM Create / Update / Delete
	Create(vocab *model.Vocabulary) error
	BulkCreate(vocabs []model.Vocabulary) error
	Update(id, userID uuid.UUID, updates map[string]interface{}) error
	UpdateMemorized(id, userID uuid.UUID, memorized bool) error
	RecordReviewResult(id, userID uuid.UUID, correct bool) (*model.Vocabulary, error)
	IncrementWrongCountByWords(userID uuid.UUID, words []string) error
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
		SELECT id, user_id, word, type, meaning, v2, v3, example, cefr_level, memorized,
		       COALESCE(correct_streak, 0) AS correct_streak,
		       COALESCE(wrong_count, 0) AS wrong_count,
		       next_review_at, last_reviewed_at, created_at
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
		SELECT id, user_id, word, type, meaning, v2, v3, example, cefr_level, memorized,
		       COALESCE(correct_streak, 0) AS correct_streak,
		       COALESCE(wrong_count, 0) AS wrong_count,
		       next_review_at, last_reviewed_at, created_at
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
		SELECT id, user_id, word, type, meaning, v2, v3, example, cefr_level, memorized,
		       COALESCE(correct_streak, 0) AS correct_streak,
		       COALESCE(wrong_count, 0) AS wrong_count,
		       next_review_at, last_reviewed_at, created_at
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

// GetExistingLowerWords uses Raw SQL to check duplicates before bulk insert
func (r *vocabularyRepository) GetExistingLowerWords(userID uuid.UUID) (map[string]bool, error) {
	var words []string
	sql := `SELECT LOWER(word) FROM vocabularies WHERE user_id = ?`
	if err := r.db.Raw(sql, userID).Scan(&words).Error; err != nil {
		return nil, err
	}
	result := make(map[string]bool, len(words))
	for _, w := range words {
		result[strings.TrimSpace(w)] = true
	}
	return result, nil
}

// GetWeakOrDueWords uses Raw SQL to return words needing SRS review (wrong answers + due dates + unmemorized)
func (r *vocabularyRepository) GetWeakOrDueWords(userID uuid.UUID, limit int) ([]model.Vocabulary, error) {
	if limit <= 0 || limit > 100 {
		limit = 30
	}

	sql := `
		WITH historical_wrong AS (
			SELECT LOWER(elem) AS w, COUNT(*)::int AS hist_wrong
			FROM game_sessions gs,
			     LATERAL jsonb_array_elements_text(
			       CASE WHEN jsonb_typeof(gs.wrong_words) = 'array' THEN gs.wrong_words ELSE '[]'::jsonb END
			     ) AS elem
			WHERE gs.user_id = ?
			GROUP BY LOWER(elem)
		)
		SELECT v.id, v.user_id, v.word, v.type, v.meaning, v.v2, v.v3, v.example, v.cefr_level, v.memorized,
		       COALESCE(v.correct_streak, 0) AS correct_streak,
		       GREATEST(COALESCE(v.wrong_count, 0), COALESCE(hw.hist_wrong, 0))::int AS wrong_count,
		       v.next_review_at, v.last_reviewed_at, v.created_at
		FROM vocabularies v
		LEFT JOIN historical_wrong hw ON hw.w = LOWER(v.word)
		WHERE v.user_id = ?
		  AND (
		    COALESCE(v.wrong_count, 0) > 0
		    OR COALESCE(hw.hist_wrong, 0) > 0
		    OR (v.next_review_at IS NOT NULL AND v.next_review_at <= NOW())
		    OR v.memorized = false
		  )
		ORDER BY
		  (CASE WHEN v.next_review_at IS NOT NULL AND v.next_review_at <= NOW() THEN 0 ELSE 1 END) ASC,
		  GREATEST(COALESCE(v.wrong_count, 0), COALESCE(hw.hist_wrong, 0)) DESC,
		  COALESCE(v.correct_streak, 0) ASC,
		  v.created_at DESC
		LIMIT ?
	`
	var vocabs []model.Vocabulary
	if err := r.db.Raw(sql, userID, userID, limit).Scan(&vocabs).Error; err != nil {
		return nil, err
	}
	if vocabs == nil {
		vocabs = []model.Vocabulary{}
	}
	return vocabs, nil
}

// Create uses GORM ORM
func (r *vocabularyRepository) Create(vocab *model.Vocabulary) error {
	return r.db.Create(vocab).Error
}

// BulkCreate uses GORM ORM CreateInBatches
func (r *vocabularyRepository) BulkCreate(vocabs []model.Vocabulary) error {
	if len(vocabs) == 0 {
		return nil
	}
	return r.db.CreateInBatches(&vocabs, 50).Error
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

// RecordReviewResult updates SRS scheduling via GORM ORM
func (r *vocabularyRepository) RecordReviewResult(id, userID uuid.UUID, correct bool) (*model.Vocabulary, error) {
	vocab, err := r.GetByID(id, userID)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	updates := map[string]interface{}{
		"last_reviewed_at": now,
	}

	if correct {
		nextStreak := vocab.CorrectStreak + 1
		// Spaced repetition intervals: 1d -> 3d -> 7d -> 14d -> 30d
		intervalDays := 1
		switch {
		case nextStreak == 2:
			intervalDays = 3
		case nextStreak == 3:
			intervalDays = 7
		case nextStreak == 4:
			intervalDays = 14
		case nextStreak >= 5:
			intervalDays = 30
		}
		updates["correct_streak"] = nextStreak
		updates["next_review_at"] = now.Add(time.Duration(intervalDays) * 24 * time.Hour)
		if nextStreak >= 3 {
			updates["memorized"] = true
		}
	} else {
		updates["correct_streak"] = 0
		updates["wrong_count"] = vocab.WrongCount + 1
		updates["next_review_at"] = now.Add(4 * time.Hour)
		updates["memorized"] = false
	}

	if err := r.Update(id, userID, updates); err != nil {
		return nil, err
	}
	return r.GetByID(id, userID)
}

// IncrementWrongCountByWords uses GORM ORM to mark wrong words from game sessions for SRS review
func (r *vocabularyRepository) IncrementWrongCountByWords(userID uuid.UUID, words []string) error {
	if len(words) == 0 {
		return nil
	}
	lowerSet := make([]string, 0, len(words))
	seen := make(map[string]bool)
	for _, w := range words {
		lw := strings.ToLower(strings.TrimSpace(w))
		if lw != "" && !seen[lw] {
			seen[lw] = true
			lowerSet = append(lowerSet, lw)
		}
	}
	if len(lowerSet) == 0 {
		return nil
	}

	now := time.Now().UTC()
	return r.db.Model(&model.Vocabulary{}).
		Where("user_id = ? AND LOWER(word) IN ?", userID, lowerSet).
		Updates(map[string]interface{}{
			"wrong_count":    gorm.Expr("COALESCE(wrong_count, 0) + 1"),
			"correct_streak": 0,
			"next_review_at": now,
		}).Error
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
