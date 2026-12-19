package webpush

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"kindee-vocab-backend/internal/model"

	wp "github.com/SherClockHolmes/webpush-go"
)

type Sender struct {
	publicKey  string
	privateKey string
	subject    string
}

func NewSender(publicKey, privateKey, subject string) *Sender {
	// webpush-go automatically prepends "mailto:" to Subscriber unless it starts with "https:".
	// Passing "mailto:user@example.com" causes "mailto:mailto:..." which Apple Web Push rejects with 403 BadJwtToken.
	subject = strings.TrimSpace(subject)
	subject = strings.TrimPrefix(subject, "mailto:")
	subject = strings.TrimPrefix(subject, "MAILTO:")
	if subject == "" {
		subject = "noreply@kindee-vocab.app"
	}
	return &Sender{
		publicKey:  publicKey,
		privateKey: privateKey,
		subject:    subject,
	}
}

func (s *Sender) IsEnabled() bool {
	return s.publicKey != "" && s.privateKey != ""
}

func (s *Sender) PublicKey() string {
	return s.publicKey
}

func (s *Sender) Send(endpoint, p256dh, auth string, payload model.PushPayload) (int, error) {
	if !s.IsEnabled() {
		return 0, errors.New("web push VAPID keys are not configured")
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return 0, err
	}

	sub := &wp.Subscription{
		Endpoint: endpoint,
		Keys: wp.Keys{
			P256dh: p256dh,
			Auth:   auth,
		},
	}

	resp, err := wp.SendNotification(body, sub, &wp.Options{
		Subscriber:      s.subject,
		VAPIDPublicKey:  s.publicKey,
		VAPIDPrivateKey: s.privateKey,
		TTL:             3600,
	})
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return resp.StatusCode, nil
	}

	respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
	return resp.StatusCode, fmt.Errorf("push service returned %d: %s", resp.StatusCode, string(respBody))
}

func IsExpiredStatus(statusCode int) bool {
	return statusCode == http.StatusNotFound || statusCode == http.StatusGone
}
