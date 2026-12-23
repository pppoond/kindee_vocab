package middleware

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/url"
	"sort"
	"strconv"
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
	jwtVerifier     *supabase.JWTVerifier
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
		jwtVerifier:     supabase.NewJWTVerifier(cfg.SupabaseURL),
		userSettingRepo: userSettingRepo,
		cfg:             cfg,
	}
}

// verifyAccessToken verifies the JWT locally via cached Supabase JWKS (<0.1ms, 0 network calls),
// falling back to remote Supabase Auth only if JWKS cannot handle the token algorithm.
func (m *AuthMiddleware) verifyAccessToken(token string) (*supabase.AuthUser, error) {
	user, err := m.jwtVerifier.Verify(token)
	if err == nil && user != nil {
		return user, nil
	}
	if errors.Is(err, supabase.ErrJWTExpired) {
		return nil, err
	}
	if errors.Is(err, supabase.ErrJWTVerifierFallback) {
		return m.authClient.GetUser(token)
	}
	return nil, err
}

func (m *AuthMiddleware) extractToken(c *fiber.Ctx) string {
	authHeader := c.Get("Authorization")
	if strings.HasPrefix(authHeader, "Bearer ") {
		return strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
	}
	return c.Cookies("access_token")
}

// extractLegacySupabaseCookies parses @supabase/ssr cookies (sb-<ref>-auth-token or chunked .0, .1, ...)
// so existing logged-in users seamlessly migrate without logging in again.
func extractLegacySupabaseCookies(c *fiber.Ctx) (accessToken string, refreshToken string) {
	type chunk struct {
		idx int
		val string
	}

	var singleVal string
	var chunks []chunk

	c.Request().Header.VisitAllCookie(func(key, value []byte) {
		name := string(key)
		val := string(value)
		if !strings.HasPrefix(name, "sb-") || !strings.Contains(name, "-auth-token") {
			return
		}
		if strings.HasSuffix(name, "-auth-token") {
			singleVal = val
			return
		}
		// Chunked format: sb-<ref>-auth-token.0, .1, ...
		dotIdx := strings.LastIndex(name, ".")
		if dotIdx != -1 {
			if idx, err := strconv.Atoi(name[dotIdx+1:]); err == nil {
				chunks = append(chunks, chunk{idx: idx, val: val})
			}
		}
	})

	raw := singleVal
	if raw == "" && len(chunks) > 0 {
		sort.Slice(chunks, func(i, j int) bool {
			return chunks[i].idx < chunks[j].idx
		})
		var sb strings.Builder
		for _, ch := range chunks {
			sb.WriteString(ch.val)
		}
		raw = sb.String()
	}

	if raw == "" {
		return "", ""
	}

	if unescaped, err := url.QueryUnescape(raw); err == nil {
		raw = unescaped
	}

	var jsonBytes []byte
	if strings.HasPrefix(raw, "base64-") {
		encoded := strings.TrimPrefix(raw, "base64-")
		if b, err := base64.RawURLEncoding.DecodeString(encoded); err == nil {
			jsonBytes = b
		} else if b, err := base64.URLEncoding.DecodeString(encoded); err == nil {
			jsonBytes = b
		} else if b, err := base64.StdEncoding.DecodeString(encoded); err == nil {
			jsonBytes = b
		}
	} else {
		jsonBytes = []byte(raw)
	}

	if len(jsonBytes) == 0 {
		return "", ""
	}

	// Format 1: JSON object {"access_token":"...","refresh_token":"..."}
	var obj struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
	}
	if err := json.Unmarshal(jsonBytes, &obj); err == nil && (obj.AccessToken != "" || obj.RefreshToken != "") {
		return obj.AccessToken, obj.RefreshToken
	}

	// Format 2: Legacy JSON array ["access_token","refresh_token",...]
	var arr []interface{}
	if err := json.Unmarshal(jsonBytes, &arr); err == nil && len(arr) >= 2 {
		at, _ := arr[0].(string)
		rt, _ := arr[1].(string)
		return at, rt
	}

	return "", ""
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
	// 1. Standard Go API cookie / Bearer token (verified locally via cached JWKS)
	token := m.extractToken(c)
	if token != "" {
		user, err := m.verifyAccessToken(token)
		if err == nil && user != nil {
			return user, token, nil
		}
	}

	// 2. Fallback: refresh via Go API refresh_token cookie
	refreshToken := c.Cookies("refresh_token")
	if refreshToken != "" {
		session, err := m.authClient.RefreshToken(refreshToken)
		if err == nil && session != nil && session.AccessToken != "" {
			m.setSessionCookies(c, session)
			if session.User != nil {
				return session.User, session.AccessToken, nil
			}
			user, err := m.verifyAccessToken(session.AccessToken)
			if err == nil && user != nil {
				return user, session.AccessToken, nil
			}
		}
	}

	// 3. Seamless migration: read legacy @supabase/ssr cookie (sb-<ref>-auth-token)
	legacyAccess, legacyRefresh := extractLegacySupabaseCookies(c)
	if legacyAccess != "" {
		if user, err := m.verifyAccessToken(legacyAccess); err == nil && user != nil {
			m.setSessionCookies(c, &supabase.SessionResponse{
				AccessToken:  legacyAccess,
				RefreshToken: legacyRefresh,
				ExpiresIn:    3600,
				User:         user,
			})
			return user, legacyAccess, nil
		}
	}
	if legacyRefresh != "" {
		if session, err := m.authClient.RefreshToken(legacyRefresh); err == nil && session != nil && session.AccessToken != "" {
			m.setSessionCookies(c, session)
			if session.User != nil {
				return session.User, session.AccessToken, nil
			}
			if user, err := m.verifyAccessToken(session.AccessToken); err == nil && user != nil {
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
