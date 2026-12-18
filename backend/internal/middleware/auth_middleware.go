package middleware

import (
	"strings"
	"time"

	"kindee-vocab-backend/internal/config"
	"kindee-vocab-backend/internal/repository"
	"kindee-vocab-backend/pkg/response"
	"kindee-vocab-backend/pkg/supabase"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

const (
	LocalUserID      = "userID"
	LocalUserEmail   = "userEmail"
	LocalAccessToken = "accessToken"
)

type AuthMiddleware struct {
	authClient      *supabase.AuthClient
	userSettingRepo repository.UserSettingRepository
	cfg             *config.Config
}

func NewAuthMiddleware(
	authClient *supabase.AuthClient,
	userSettingRepo repository.UserSettingRepository,
	cfg *config.Config,
) *AuthMiddleware {
	return &AuthMiddleware{
		authClient:      authClient,
		userSettingRepo: userSettingRepo,
		cfg:             cfg,
	}
}

func (m *AuthMiddleware) extractToken(c *fiber.Ctx) string {
	authHeader := c.Get("Authorization")
	if strings.HasPrefix(authHeader, "Bearer ") {
		return strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
	}
	return c.Cookies("access_token")
}

func (m *AuthMiddleware) setSessionCookies(c *fiber.Ctx, session *supabase.SessionResponse) {
	maxAge := session.ExpiresIn
	if maxAge <= 0 {
		maxAge = 3600
	}
	c.Cookie(&fiber.Cookie{
		Name:     "access_token",
		Value:    session.AccessToken,
		Path:     "/",
		Domain:   m.cfg.CookieDomain,
		MaxAge:   maxAge,
		Expires:  time.Now().Add(time.Duration(maxAge) * time.Second),
		HTTPOnly: true,
		Secure:   m.cfg.CookieSecure,
		SameSite: m.cfg.CookieSameSite,
	})
	if session.RefreshToken != "" {
		c.Cookie(&fiber.Cookie{
			Name:     "refresh_token",
			Value:    session.RefreshToken,
			Path:     "/",
			Domain:   m.cfg.CookieDomain,
			MaxAge:   60 * 60 * 24 * 30, // 30 days
			Expires:  time.Now().Add(30 * 24 * time.Hour),
			HTTPOnly: true,
			Secure:   m.cfg.CookieSecure,
			SameSite: m.cfg.CookieSameSite,
		})
	}
}

func (m *AuthMiddleware) verifyOrRefresh(c *fiber.Ctx) (*supabase.AuthUser, string, error) {
	token := m.extractToken(c)
	if token != "" {
		user, err := m.authClient.GetUser(token)
		if err == nil && user != nil {
			return user, token, nil
		}
	}

	// Fallback: try refreshing with refresh_token cookie
	refreshToken := c.Cookies("refresh_token")
	if refreshToken != "" {
		session, err := m.authClient.RefreshToken(refreshToken)
		if err == nil && session != nil && session.AccessToken != "" {
			m.setSessionCookies(c, session)
			if session.User != nil {
				return session.User, session.AccessToken, nil
			}
			user, err := m.authClient.GetUser(session.AccessToken)
			if err == nil && user != nil {
				return user, session.AccessToken, nil
			}
		}
	}

	return nil, "", fiber.ErrUnauthorized
}

func (m *AuthMiddleware) RequireAuth() fiber.Handler {
	return func(c *fiber.Ctx) error {
		user, token, err := m.verifyOrRefresh(c)
		if err != nil || user == nil {
			return response.Error(c, fiber.StatusUnauthorized, "Unauthorized. Please login.")
		}

		uid, err := uuid.Parse(user.ID)
		if err != nil {
			return response.Error(c, fiber.StatusUnauthorized, "Invalid user ID")
		}

		c.Locals(LocalUserID, uid)
		c.Locals(LocalUserEmail, user.Email)
		c.Locals(LocalAccessToken, token)
		return c.Next()
	}
}

func (m *AuthMiddleware) RequireAdmin() fiber.Handler {
	return func(c *fiber.Ctx) error {
		uid, ok := c.Locals(LocalUserID).(uuid.UUID)
		if !ok {
			return response.Error(c, fiber.StatusUnauthorized, "Unauthorized")
		}

		setting, err := m.userSettingRepo.GetByUserID(uid)
		if err != nil || setting == nil || setting.Role != "admin" {
			return response.Error(c, fiber.StatusForbidden, "Forbidden: admin access required")
		}

		return c.Next()
	}
}
