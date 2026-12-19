package usecase

import (
	"errors"
	"fmt"
	"net/url"
	"strings"

	"kindee-vocab-backend/internal/repository"
	"kindee-vocab-backend/pkg/mailer"
	"kindee-vocab-backend/pkg/supabase"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type AuthMeResult struct {
	ID            string `json:"id"`
	Email         string `json:"email"`
	Role          string `json:"role"`
	WordSortOrder string `json:"word_sort_order"`
}

type AuthUsecase interface {
	Login(email, password string) (*supabase.SessionResponse, error)
	Register(email, password string) (*supabase.SessionResponse, error)
	Logout(accessToken string) error
	Refresh(refreshToken string) (*supabase.SessionResponse, error)
	ForgotPassword(email, redirectTo string) error
	UpdatePassword(accessToken, newPassword string) error
	ExchangeCode(authCode, codeVerifier string) (*supabase.SessionResponse, error)
	VerifyRecovery(tokenHash string) (*supabase.SessionResponse, error)
	GetMe(accessToken string) (*AuthMeResult, error)
}

type authUsecase struct {
	authClient      *supabase.AuthClient
	userSettingRepo repository.UserSettingRepository
	mailer          *mailer.Mailer
	serviceRoleKey  string
}

func NewAuthUsecase(
	authClient *supabase.AuthClient,
	userSettingRepo repository.UserSettingRepository,
	mailClient *mailer.Mailer,
	serviceRoleKey string,
) AuthUsecase {
	return &authUsecase{
		authClient:      authClient,
		userSettingRepo: userSettingRepo,
		mailer:          mailClient,
		serviceRoleKey:  serviceRoleKey,
	}
}

func (u *authUsecase) Login(email, password string) (*supabase.SessionResponse, error) {
	return u.authClient.SignInWithPassword(email, password)
}

func (u *authUsecase) Register(email, password string) (*supabase.SessionResponse, error) {
	return u.authClient.SignUp(email, password)
}

func (u *authUsecase) Logout(accessToken string) error {
	if accessToken == "" {
		return nil
	}
	return u.authClient.SignOut(accessToken)
}

func (u *authUsecase) Refresh(refreshToken string) (*supabase.SessionResponse, error) {
	return u.authClient.RefreshToken(refreshToken)
}

func (u *authUsecase) ForgotPassword(email, redirectTo string) error {
	// If custom Mailer (Resend / SMTP) + Service Role Key are configured,
	// generate a recovery link via Supabase Admin API and send our own branded email.
	if u.mailer != nil && u.mailer.IsConfigured() && u.serviceRoleKey != "" {
		linkResp, err := u.authClient.GenerateRecoveryLink(u.serviceRoleKey, email, redirectTo)
		if err != nil {
			return err
		}

		resetLink := linkResp.ActionLink
		// Prefer direct callback link with token_hash so our Next.js /auth/callback exchanges it cleanly
		if linkResp.HashedToken != "" && redirectTo != "" {
			sep := "?"
			if strings.Contains(redirectTo, "?") {
				sep = "&"
			}
			resetLink = fmt.Sprintf(
				"%s%stoken_hash=%s&type=recovery",
				redirectTo,
				sep,
				url.QueryEscape(linkResp.HashedToken),
			)
		}

		return u.mailer.SendResetPassword(email, resetLink)
	}

	// Fallback: let Supabase send the recovery email directly (works with Supabase Custom SMTP)
	return u.authClient.RecoverPassword(email, redirectTo)
}

func (u *authUsecase) UpdatePassword(accessToken, newPassword string) error {
	return u.authClient.UpdatePassword(accessToken, newPassword)
}

func (u *authUsecase) ExchangeCode(authCode, codeVerifier string) (*supabase.SessionResponse, error) {
	return u.authClient.ExchangeCodeForSession(authCode, codeVerifier)
}

func (u *authUsecase) VerifyRecovery(tokenHash string) (*supabase.SessionResponse, error) {
	return u.authClient.VerifyRecoveryToken(tokenHash)
}

func (u *authUsecase) GetMe(accessToken string) (*AuthMeResult, error) {
	user, err := u.authClient.GetUser(accessToken)
	if err != nil {
		return nil, err
	}

	result := &AuthMeResult{
		ID:            user.ID,
		Email:         user.Email,
		Role:          "user",
		WordSortOrder: "newest",
	}

	if uid, err := uuid.Parse(user.ID); err == nil {
		setting, err := u.userSettingRepo.GetByUserID(uid)
		if err == nil && setting != nil {
			if setting.Role != "" {
				result.Role = setting.Role
			}
			if setting.WordSortOrder != "" {
				result.WordSortOrder = setting.WordSortOrder
			}
		} else if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return result, nil
		}
	}

	return result, nil
}
