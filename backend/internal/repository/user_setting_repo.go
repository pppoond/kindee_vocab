package repository

import (
	"errors"
	"time"

	"kindee-vocab-backend/internal/model"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type UserSettingRepository interface {
	// Raw SQL GET
	GetByUserID(userID uuid.UUID) (*model.UserSetting, error)
	GetWeeklyLeaderboard(limit int) ([]model.LeaderboardEntry, error)

	// GORM ORM Create / Update (Upsert)
	UpsertSortOrder(userID uuid.UUID, sortOrder string) error
	UpsertProfile(userID uuid.UUID, displayName *string, avatarID string, showOnLeaderboard bool) error
	AddXPAndUpdateStreak(userID uuid.UUID, xpGain int, playDate time.Time) (*model.UserSetting, error)
}

type userSettingRepository struct {
	db *gorm.DB
}

func NewUserSettingRepository(db *gorm.DB) UserSettingRepository {
	return &userSettingRepository{db: db}
}

// GetByUserID uses Raw SQL
func (r *userSettingRepository) GetByUserID(userID uuid.UUID) (*model.UserSetting, error) {
	var setting model.UserSetting
	sql := `
		SELECT id, user_id, role, word_sort_order,
		       display_name, COALESCE(avatar_id, 'knight') AS avatar_id,
		       COALESCE(show_on_leaderboard, true) AS show_on_leaderboard,
		       COALESCE(xp, 0) AS xp,
		       COALESCE(current_streak, 0) AS current_streak,
		       COALESCE(longest_streak, 0) AS longest_streak,
		       last_played_date, created_at, updated_at
		FROM user_settings
		WHERE user_id = ?
		LIMIT 1
	`
	tx := r.db.Raw(sql, userID).Scan(&setting)
	if tx.Error != nil {
		return nil, tx.Error
	}
	if tx.RowsAffected == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return &setting, nil
}

// GetWeeklyLeaderboard uses Raw SQL to aggregate the last 7 days of game_sessions
func (r *userSettingRepository) GetWeeklyLeaderboard(limit int) ([]model.LeaderboardEntry, error) {
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	sql := `
		SELECT
			ROW_NUMBER() OVER (ORDER BY SUM(gs.correct_count) DESC, COALESCE(us.xp, 0) DESC)::int AS rank,
			gs.user_id::text AS user_id,
			COALESCE(NULLIF(TRIM(us.display_name), ''), 'Adventurer #' || UPPER(LEFT(gs.user_id::text, 4))) AS display_name,
			COALESCE(us.avatar_id, 'knight') AS avatar_id,
			COALESCE(SUM(gs.correct_count), 0)::int AS weekly_correct,
			COUNT(gs.id)::int AS weekly_games,
			COALESCE(us.xp, 0)::int AS xp,
			COALESCE(us.current_streak, 0)::int AS current_streak
		FROM game_sessions gs
		LEFT JOIN user_settings us ON us.user_id = gs.user_id
		WHERE gs.played_at >= NOW() - INTERVAL '7 days'
		  AND COALESCE(us.show_on_leaderboard, true) = true
		GROUP BY gs.user_id, us.display_name, us.avatar_id, us.xp, us.current_streak
		HAVING SUM(gs.correct_count) > 0
		ORDER BY weekly_correct DESC, xp DESC
		LIMIT ?
	`
	var entries []model.LeaderboardEntry
	if err := r.db.Raw(sql, limit).Scan(&entries).Error; err != nil {
		return nil, err
	}
	if entries == nil {
		entries = []model.LeaderboardEntry{}
	}
	for i := range entries {
		lvl, _, _ := model.CalculateLevel(entries[i].XP)
		entries[i].Level = lvl
	}
	return entries, nil
}

// UpsertSortOrder uses GORM ORM
func (r *userSettingRepository) UpsertSortOrder(userID uuid.UUID, sortOrder string) error {
	now := time.Now().UTC()
	setting := model.UserSetting{
		UserID:            userID,
		Role:              "user",
		WordSortOrder:     sortOrder,
		AvatarID:          "knight",
		ShowOnLeaderboard: true,
		CreatedAt:         now,
		UpdatedAt:         now,
	}

	return r.db.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "user_id"}},
		DoUpdates: clause.Assignments(map[string]interface{}{
			"word_sort_order": sortOrder,
			"updated_at":      now,
		}),
	}).Create(&setting).Error
}

// UpsertProfile uses GORM ORM
func (r *userSettingRepository) UpsertProfile(userID uuid.UUID, displayName *string, avatarID string, showOnLeaderboard bool) error {
	now := time.Now().UTC()
	setting := model.UserSetting{
		UserID:            userID,
		Role:              "user",
		WordSortOrder:     "newest",
		DisplayName:       displayName,
		AvatarID:          avatarID,
		ShowOnLeaderboard: showOnLeaderboard,
		CreatedAt:         now,
		UpdatedAt:         now,
	}

	return r.db.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "user_id"}},
		DoUpdates: clause.Assignments(map[string]interface{}{
			"display_name":        displayName,
			"avatar_id":           avatarID,
			"show_on_leaderboard": showOnLeaderboard,
			"updated_at":          now,
		}),
	}).Create(&setting).Error
}

// AddXPAndUpdateStreak uses Raw SQL to read current state and GORM ORM to upsert updated XP & streak
func (r *userSettingRepository) AddXPAndUpdateStreak(userID uuid.UUID, xpGain int, playDate time.Time) (*model.UserSetting, error) {
	if xpGain < 0 {
		xpGain = 0
	}

	// Normalize playDate to YYYY-MM-DD in Asia/Bangkok timezone
	bkk, err := time.LoadLocation("Asia/Bangkok")
	if err != nil {
		bkk = time.FixedZone("ICT", 7*3600)
	}
	todayLocal := playDate.In(bkk)
	todayDate := time.Date(todayLocal.Year(), todayLocal.Month(), todayLocal.Day(), 0, 0, 0, 0, time.UTC)

	existing, err := r.GetByUserID(userID)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	newXP := xpGain
	currentStreak := 1
	longestStreak := 1

	if existing != nil {
		newXP = existing.XP + xpGain
		currentStreak = existing.CurrentStreak
		longestStreak = existing.LongestStreak

		if existing.LastPlayedDate != nil {
			last := time.Date(existing.LastPlayedDate.Year(), existing.LastPlayedDate.Month(), existing.LastPlayedDate.Day(), 0, 0, 0, 0, time.UTC)
			diffDays := int(todayDate.Sub(last).Hours() / 24)
			switch {
			case diffDays == 0:
				if currentStreak < 1 {
					currentStreak = 1
				}
			case diffDays == 1:
				currentStreak++
			case diffDays > 1:
				currentStreak = 1
			}
		} else {
			currentStreak = 1
		}

		if currentStreak > longestStreak {
			longestStreak = currentStreak
		}
	}

	now := time.Now().UTC()
	setting := model.UserSetting{
		UserID:            userID,
		Role:              "user",
		WordSortOrder:     "newest",
		AvatarID:          "knight",
		ShowOnLeaderboard: true,
		XP:                newXP,
		CurrentStreak:     currentStreak,
		LongestStreak:     longestStreak,
		LastPlayedDate:    &todayDate,
		CreatedAt:         now,
		UpdatedAt:         now,
	}

	if err := r.db.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "user_id"}},
		DoUpdates: clause.Assignments(map[string]interface{}{
			"xp":               newXP,
			"current_streak":   currentStreak,
			"longest_streak":   longestStreak,
			"last_played_date": todayDate,
			"updated_at":       now,
		}),
	}).Create(&setting).Error; err != nil {
		return nil, err
	}

	return r.GetByUserID(userID)
}
