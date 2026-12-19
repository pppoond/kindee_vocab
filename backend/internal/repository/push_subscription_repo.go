package repository

import (
	"time"

	"kindee-vocab-backend/internal/model"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type PushSubscriptionRepository interface {
	// Raw SQL GET
	GetByUserID(userID uuid.UUID) ([]model.PushSubscription, error)
	CountByUserID(userID uuid.UUID) (int64, error)
	GetReminderTargets(todayLocalDate string) ([]model.PushReminderTarget, error)

	// GORM ORM Create / Update / Delete
	Upsert(sub *model.PushSubscription) error
	DeleteByUserAndEndpoint(userID uuid.UUID, endpoint string) error
	DeleteByEndpoint(endpoint string) error
}

type pushSubscriptionRepository struct {
	db *gorm.DB
}

func NewPushSubscriptionRepository(db *gorm.DB) PushSubscriptionRepository {
	return &pushSubscriptionRepository{db: db}
}

// GetByUserID uses Raw SQL
func (r *pushSubscriptionRepository) GetByUserID(userID uuid.UUID) ([]model.PushSubscription, error) {
	var subs []model.PushSubscription
	sql := `
		SELECT id, user_id, endpoint, p256dh, auth, user_agent, created_at, updated_at
		FROM push_subscriptions
		WHERE user_id = ?
		ORDER BY updated_at DESC
	`
	if err := r.db.Raw(sql, userID).Scan(&subs).Error; err != nil {
		return nil, err
	}
	if subs == nil {
		subs = []model.PushSubscription{}
	}
	return subs, nil
}

// CountByUserID uses Raw SQL
func (r *pushSubscriptionRepository) CountByUserID(userID uuid.UUID) (int64, error) {
	var count int64
	sql := `SELECT COUNT(*)::bigint FROM push_subscriptions WHERE user_id = ?`
	if err := r.db.Raw(sql, userID).Scan(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}

// GetReminderTargets uses Raw SQL to find push subscriptions for users who have not played today
func (r *pushSubscriptionRepository) GetReminderTargets(todayLocalDate string) ([]model.PushReminderTarget, error) {
	var targets []model.PushReminderTarget
	sql := `
		SELECT
			ps.user_id,
			ps.endpoint,
			ps.p256dh,
			ps.auth,
			COALESCE(NULLIF(TRIM(us.display_name), ''), 'นักผจญภัย') AS display_name,
			COALESCE(us.current_streak, 0)::int AS current_streak
		FROM push_subscriptions ps
		LEFT JOIN user_settings us ON us.user_id = ps.user_id
		WHERE us.last_played_date IS NULL
		   OR us.last_played_date < ?::date
	`
	if err := r.db.Raw(sql, todayLocalDate).Scan(&targets).Error; err != nil {
		return nil, err
	}
	if targets == nil {
		targets = []model.PushReminderTarget{}
	}
	return targets, nil
}

// Upsert uses GORM ORM
func (r *pushSubscriptionRepository) Upsert(sub *model.PushSubscription) error {
	now := time.Now().UTC()
	sub.CreatedAt = now
	sub.UpdatedAt = now

	return r.db.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "endpoint"}},
		DoUpdates: clause.Assignments(map[string]interface{}{
			"user_id":    sub.UserID,
			"p256dh":     sub.P256dh,
			"auth":       sub.Auth,
			"user_agent": sub.UserAgent,
			"updated_at": now,
		}),
	}).Create(sub).Error
}

// DeleteByUserAndEndpoint uses GORM ORM
func (r *pushSubscriptionRepository) DeleteByUserAndEndpoint(userID uuid.UUID, endpoint string) error {
	return r.db.Where("user_id = ? AND endpoint = ?", userID, endpoint).
		Delete(&model.PushSubscription{}).Error
}

// DeleteByEndpoint uses GORM ORM (used to clean up expired 404/410 subscriptions)
func (r *pushSubscriptionRepository) DeleteByEndpoint(endpoint string) error {
	return r.db.Where("endpoint = ?", endpoint).
		Delete(&model.PushSubscription{}).Error
}
