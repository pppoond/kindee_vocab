package usecase

import (
	"errors"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"kindee-vocab-backend/internal/model"
	"kindee-vocab-backend/internal/repository"
	"kindee-vocab-backend/pkg/webpush"

	"github.com/google/uuid"
)

type SubscribePushInput struct {
	Endpoint  string `json:"endpoint"`
	P256dh    string `json:"p256dh"`
	Auth      string `json:"auth"`
	UserAgent string `json:"user_agent"`
}

type PushStatus struct {
	Enabled      bool  `json:"enabled"`
	Subscribed   bool  `json:"subscribed"`
	DeviceCount  int64 `json:"device_count"`
	ReminderHour int   `json:"reminder_hour"`
}

type PushUsecase interface {
	GetPublicKey() string
	GetStatus(userID uuid.UUID) (*PushStatus, error)
	Subscribe(userID uuid.UUID, input SubscribePushInput) error
	Unsubscribe(userID uuid.UUID, endpoint string) error
	SendTest(userID uuid.UUID) (int, error)
	SendDailyStreakReminders(slot string) (sent int, cleaned int, err error)
	StartDailyScheduler()
}

type pushUsecase struct {
	repo         repository.PushSubscriptionRepository
	sender       *webpush.Sender
	mu           sync.Mutex
	// Tracks last YYYY-MM-DD (Bangkok) per slot ("morning" / "evening") to prevent duplicate dispatches.
	lastRunDates map[string]string
}

func NewPushUsecase(repo repository.PushSubscriptionRepository, sender *webpush.Sender) PushUsecase {
	return &pushUsecase{
		repo:         repo,
		sender:       sender,
		lastRunDates: make(map[string]string),
	}
}

func (u *pushUsecase) GetPublicKey() string {
	return u.sender.PublicKey()
}

func (u *pushUsecase) GetStatus(userID uuid.UUID) (*PushStatus, error) {
	count, err := u.repo.CountByUserID(userID)
	if err != nil {
		return nil, err
	}
	return &PushStatus{
		Enabled:      u.sender.IsEnabled(),
		Subscribed:   count > 0,
		DeviceCount:  count,
		ReminderHour: 20, // 20:00 Asia/Bangkok
	}, nil
}

func (u *pushUsecase) Subscribe(userID uuid.UUID, input SubscribePushInput) error {
	endpoint := strings.TrimSpace(input.Endpoint)
	p256dh := strings.TrimSpace(input.P256dh)
	auth := strings.TrimSpace(input.Auth)

	if endpoint == "" || p256dh == "" || auth == "" {
		return errors.New("endpoint, p256dh, and auth are required")
	}

	ua := strings.TrimSpace(input.UserAgent)
	if len(ua) > 300 {
		ua = ua[:300]
	}

	sub := &model.PushSubscription{
		UserID:    userID,
		Endpoint:  endpoint,
		P256dh:    p256dh,
		Auth:      auth,
		UserAgent: ua,
	}
	return u.repo.Upsert(sub)
}

func (u *pushUsecase) Unsubscribe(userID uuid.UUID, endpoint string) error {
	endpoint = strings.TrimSpace(endpoint)
	if endpoint == "" {
		return errors.New("endpoint is required")
	}
	return u.repo.DeleteByUserAndEndpoint(userID, endpoint)
}

func (u *pushUsecase) SendTest(userID uuid.UUID) (int, error) {
	if !u.sender.IsEnabled() {
		return 0, errors.New("ระบบแจ้งเตือนยังไม่ได้ตั้งค่า VAPID keys")
	}

	subs, err := u.repo.GetByUserID(userID)
	if err != nil {
		return 0, err
	}
	if len(subs) == 0 {
		return 0, errors.New("ยังไม่มีอุปกรณ์ที่เปิดรับแจ้งเตือน")
	}

	payload := model.PushPayload{
		Title: "🔔 ทดสอบแจ้งเตือน Kindee Vocab",
		Body:  "เยี่ยมเลย! ระบบจะเตือนคุณตอน 06:00 น. และ 20:00 น. หากยังไม่ได้เล่นเพื่อรักษา Streak 🔥",
		URL:   "/dashboard",
		Tag:   "kindee-test",
	}

	sent := 0
	for _, sub := range subs {
		statusCode, sendErr := u.sender.Send(sub.Endpoint, sub.P256dh, sub.Auth, payload)
		if sendErr != nil {
			if webpush.IsExpiredStatus(statusCode) {
				_ = u.repo.DeleteByEndpoint(sub.Endpoint)
			}
			log.Printf("[push] test send failed (status=%d): %v", statusCode, sendErr)
			continue
		}
		sent++
	}

	if sent == 0 {
		return 0, errors.New("ส่งแจ้งเตือนไม่สำเร็จ กรุณาลองปิดแล้วเปิดแจ้งเตือนใหม่อีกครั้ง")
	}
	return sent, nil
}

func (u *pushUsecase) SendDailyStreakReminders(slot string) (int, int, error) {
	if !u.sender.IsEnabled() {
		return 0, 0, nil
	}

	bkk, err := time.LoadLocation("Asia/Bangkok")
	if err != nil {
		bkk = time.FixedZone("ICT", 7*3600)
	}
	todayStr := time.Now().In(bkk).Format("2006-01-02")

	targets, err := u.repo.GetReminderTargets(todayStr)
	if err != nil {
		return 0, 0, err
	}

	sent := 0
	cleaned := 0
	for _, t := range targets {
		var payload model.PushPayload
		if slot == "morning" {
			if t.CurrentStreak > 0 {
				payload = model.PushPayload{
					Title: "☀️ อรุณสวัสดิ์! มาอุ่นเครื่องต่อ Streak กัน",
					Body:  fmt.Sprintf("Streak %d วันติดกำลังรออยู่ มาฝึกศัพท์ตอนเช้าแค่ 1 นาทีให้สมองตื่นกัน!", t.CurrentStreak),
					URL:   "/dashboard",
					Tag:   "kindee-daily-morning",
				}
			} else {
				payload = model.PushPayload{
					Title: "☀️ เช้านี้มาเก็บศัพท์กันสัก 5 คำไหม?",
					Body:  "เริ่มต้นวันใหม่แบบปังๆ เข้ามาเล่นเกมทายศัพท์เก็บ XP + เริ่ม Streak แรกของวันกัน!",
					URL:   "/dashboard",
					Tag:   "kindee-daily-morning",
				}
			}
		} else {
			if t.CurrentStreak > 0 {
				payload = model.PushPayload{
					Title: "🔥 อย่าปล่อยให้ Streak ดับนะ!",
					Body:  fmt.Sprintf("คุณมี Streak %d วันติดแล้ว เข้ามาเล่นแค่ 1 นาทีเพื่อรักษาสถิติกัน!", t.CurrentStreak),
					URL:   "/dashboard",
					Tag:   "kindee-daily-evening",
				}
			} else {
				payload = model.PushPayload{
					Title: "⚔️ มอนสเตอร์คำศัพท์รออยู่!",
					Body:  "วันนี้ยังไม่ได้ฝึกศัพท์เลย เข้ามาเก็บ XP และเริ่ม Streak แรกของวันกันไหม?",
					URL:   "/dashboard",
					Tag:   "kindee-daily-evening",
				}
			}
		}

		statusCode, sendErr := u.sender.Send(t.Endpoint, t.P256dh, t.Auth, payload)
		if sendErr != nil {
			if webpush.IsExpiredStatus(statusCode) {
				if delErr := u.repo.DeleteByEndpoint(t.Endpoint); delErr == nil {
					cleaned++
				}
			} else {
				log.Printf("[push] daily %s send failed for user %s (status=%d): %v", slot, t.UserID, statusCode, sendErr)
			}
			continue
		}
		sent++
	}

	return sent, cleaned, nil
}

func (u *pushUsecase) StartDailyScheduler() {
	if !u.sender.IsEnabled() {
		log.Println("[push] VAPID keys not configured; daily push scheduler disabled")
		return
	}

	bkk, err := time.LoadLocation("Asia/Bangkok")
	if err != nil {
		bkk = time.FixedZone("ICT", 7*3600)
	}

	log.Println("[push] Daily PWA streak reminder scheduler started (06:00 & 20:00 Asia/Bangkok)")

	go func() {
		ticker := time.NewTicker(1 * time.Minute)
		defer ticker.Stop()

		for range ticker.C {
			now := time.Now().In(bkk)
			if now.Minute() > 5 {
				continue
			}

			var slot string
			switch now.Hour() {
			case 6:
				slot = "morning"
			case 20:
				slot = "evening"
			default:
				continue
			}

			todayStr := now.Format("2006-01-02")
			u.mu.Lock()
			if u.lastRunDates[slot] == todayStr {
				u.mu.Unlock()
				continue
			}
			u.lastRunDates[slot] = todayStr
			u.mu.Unlock()

			sent, cleaned, runErr := u.SendDailyStreakReminders(slot)
			if runErr != nil {
				log.Printf("[push] daily %s reminder job error: %v", slot, runErr)
				continue
			}
			log.Printf("[push] daily %s reminder job finished (%s): sent=%d, cleaned_expired=%d", slot, todayStr, sent, cleaned)
		}
	}()
}
