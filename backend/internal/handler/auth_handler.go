package handler

import (
	"strings"
	"time"

	"kindee-vocab-backend/internal/config"
	"kindee-vocab-backend/internal/middleware"
	"kindee-vocab-backend/internal/usecase"
	"kindee-vocab-backend/pkg/response"
	"kindee-vocab-backend/pkg/supabase"

	"github.com/gofiber/fiber/v2"
)

type AuthHandler struct {
	uc  usecase.AuthUsecase
	cfg *config.Config
}

func NewAuthHandler(uc usecase.AuthUsecase, cfg *config.Config) *AuthHandler {
	return &AuthHandler{uc: uc, cfg: cfg}
}

func (h *AuthHandler) setSessionCookies(c *fiber.Ctx, session *supabase.SessionResponse) {
	if session == nil || session.AccessToken == "" {
		return
	}
	maxAge := session.ExpiresIn
	if maxAge <= 0 {
		maxAge = 3600
	}
	c.Cookie(&fiber.Cookie{
		Name:     "access_token",
		Value:    session.AccessToken,
		Path:     "/",
		Domain:   h.cfg.CookieDomain,
		MaxAge:   maxAge,
		Expires:  time.Now().Add(time.Duration(maxAge) * time.Second),
		HTTPOnly: true,
		Secure:   h.cfg.CookieSecure,
		SameSite: h.cfg.CookieSameSite,
	})
	if session.RefreshToken != "" {
		c.Cookie(&fiber.Cookie{
			Name:     "refresh_token",
			Value:    session.RefreshToken,
			Path:     "/",
			Domain:   h.cfg.CookieDomain,
			MaxAge:   60 * 60 * 24 * 30,
			Expires:  time.Now().Add(30 * 24 * time.Hour),
			HTTPOnly: true,
			Secure:   h.cfg.CookieSecure,
			SameSite: h.cfg.CookieSameSite,
		})
	}
}

func (h *AuthHandler) clearSessionCookies(c *fiber.Ctx) {
	c.Cookie(&fiber.Cookie{
		Name:     "access_token",
		Value:    "",
		Path:     "/",
		Domain:   h.cfg.CookieDomain,
		MaxAge:   -1,
		Expires:  time.Unix(0, 0),
		HTTPOnly: true,
		Secure:   h.cfg.CookieSecure,
		SameSite: h.cfg.CookieSameSite,
	})
	c.Cookie(&fiber.Cookie{
		Name:     "refresh_token",
		Value:    "",
		Path:     "/",
		Domain:   h.cfg.CookieDomain,
		MaxAge:   -1,
		Expires:  time.Unix(0, 0),
		HTTPOnly: true,
		Secure:   h.cfg.CookieSecure,
		SameSite: h.cfg.CookieSameSite,
	})

	// Also clear any legacy @supabase/ssr cookies so logout is clean
	var legacyCookieNames []string
	c.Request().Header.VisitAllCookie(func(key, _ []byte) {
		name := string(key)
		if strings.HasPrefix(name, "sb-") && strings.Contains(name, "-auth-token") {
			legacyCookieNames = append(legacyCookieNames, name)
		}
	})
	for _, name := range legacyCookieNames {
		c.Cookie(&fiber.Cookie{
			Name:     name,
			Value:    "",
			Path:     "/",
			Domain:   h.cfg.CookieDomain,
			MaxAge:   -1,
			Expires:  time.Unix(0, 0),
			Secure:   h.cfg.CookieSecure,
			SameSite: h.cfg.CookieSameSite,
		})
	}
}

func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var body struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := c.BodyParser(&body); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Invalid request body")
	}

	session, err := h.uc.Login(strings.TrimSpace(body.Email), body.Password)
	if err != nil {
		return response.Error(c, fiber.StatusUnauthorized, err.Error())
	}

	h.setSessionCookies(c, session)
	return response.OK(c, fiber.Map{
		"user":         session.User,
		"access_token": session.AccessToken,
		"expires_in":   session.ExpiresIn,
	})
}

func (h *AuthHandler) Register(c *fiber.Ctx) error {
	var body struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := c.BodyParser(&body); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Invalid request body")
	}

	session, err := h.uc.Register(strings.TrimSpace(body.Email), body.Password)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}

	if session.AccessToken != "" {
		h.setSessionCookies(c, session)
	}

	return response.Created(c, fiber.Map{
		"user": session.User,
	})
}

func (h *AuthHandler) Logout(c *fiber.Ctx) error {
	token := c.Cookies("access_token")
	if authHeader := c.Get("Authorization"); strings.HasPrefix(authHeader, "Bearer ") {
		token = strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
	}

	_ = h.uc.Logout(token)
	h.clearSessionCookies(c)
	return response.OK(c, fiber.Map{"logged_out": true})
}

func (h *AuthHandler) Refresh(c *fiber.Ctx) error {
	refreshToken := c.Cookies("refresh_token")
	if refreshToken == "" {
		var body struct {
			RefreshToken string `json:"refresh_token"`
		}
		if err := c.BodyParser(&body); err == nil {
			refreshToken = body.RefreshToken
		}
	}

	if refreshToken == "" {
		return response.Error(c, fiber.StatusUnauthorized, "Missing refresh token")
	}

	session, err := h.uc.Refresh(refreshToken)
	if err != nil {
		h.clearSessionCookies(c)
		return response.Error(c, fiber.StatusUnauthorized, err.Error())
	}

	h.setSessionCookies(c, session)
	return response.OK(c, fiber.Map{
		"user":         session.User,
		"access_token": session.AccessToken,
		"expires_in":   session.ExpiresIn,
	})
}

func (h *AuthHandler) ForgotPassword(c *fiber.Ctx) error {
	var body struct {
		Email      string `json:"email"`
		RedirectTo string `json:"redirect_to"`
	}
	if err := c.BodyParser(&body); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Invalid request body")
	}

	if err := h.uc.ForgotPassword(strings.TrimSpace(body.Email), body.RedirectTo); err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}

	return response.OK(c, fiber.Map{"sent": true})
}

func (h *AuthHandler) UpdatePassword(c *fiber.Ctx) error {
	var body struct {
		Password    string `json:"password"`
		AccessToken string `json:"access_token"`
	}
	if err := c.BodyParser(&body); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Invalid request body")
	}
	if len(body.Password) < 6 {
		return response.Error(c, fiber.StatusBadRequest, "Password must be at least 6 characters")
	}

	token, _ := c.Locals(middleware.LocalAccessToken).(string)
	if token == "" {
		if authHeader := c.Get("Authorization"); strings.HasPrefix(authHeader, "Bearer ") {
			token = strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
		}
	}
	if token == "" {
		token = c.Cookies("access_token")
	}
	if token == "" {
		token = body.AccessToken
	}
	if token == "" {
		return response.Error(c, fiber.StatusUnauthorized, "Unauthorized. Please open the reset link from your email again.")
	}

	if err := h.uc.UpdatePassword(token, body.Password); err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}

	return response.OK(c, fiber.Map{"updated": true})
}

func (h *AuthHandler) ExchangeCode(c *fiber.Ctx) error {
	var body struct {
		Code         string `json:"code"`
		CodeVerifier string `json:"code_verifier"`
	}
	if err := c.BodyParser(&body); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Invalid request body")
	}

	session, err := h.uc.ExchangeCode(body.Code, body.CodeVerifier)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}

	h.setSessionCookies(c, session)
	return response.OK(c, fiber.Map{
		"user":          session.User,
		"access_token":  session.AccessToken,
		"refresh_token": session.RefreshToken,
		"expires_in":    session.ExpiresIn,
	})
}

func (h *AuthHandler) VerifyRecovery(c *fiber.Ctx) error {
	var body struct {
		TokenHash string `json:"token_hash"`
	}
	if err := c.BodyParser(&body); err != nil || strings.TrimSpace(body.TokenHash) == "" {
		return response.Error(c, fiber.StatusBadRequest, "Invalid or missing token_hash")
	}

	session, err := h.uc.VerifyRecovery(strings.TrimSpace(body.TokenHash))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}

	h.setSessionCookies(c, session)
	return response.OK(c, fiber.Map{
		"user":         session.User,
		"access_token": session.AccessToken,
		"expires_in":   session.ExpiresIn,
	})
}

func (h *AuthHandler) Me(c *fiber.Ctx) error {
	token, _ := c.Locals(middleware.LocalAccessToken).(string)
	me, err := h.uc.GetMe(token)
	if err != nil {
		return response.Error(c, fiber.StatusUnauthorized, err.Error())
	}
	return response.OK(c, me)
}
