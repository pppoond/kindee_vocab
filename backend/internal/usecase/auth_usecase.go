package usecase

import (
	"errors"

	"kindee-vocab-backend/internal/repository"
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
	GetMe(accessToken string) (*AuthMeResult, error)
}

type authUsecase struct {
	authClient      *supabase.AuthClient
	userSettingRepo repository.UserSettingRepository
}

func NewAuthUsecase(authClient *supabase.AuthClient, userSettingRepo repository.UserSettingRepository) AuthUsecase {
	return &authUsecase{
		authClient:      authClient,
		userSettingRepo: userSettingRepo,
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
	return u.authClient.RecoverPassword(email, redirectTo)
}

func (u *authUsecase) UpdatePassword(accessToken, newPassword string) error {
	return u.authClient.UpdatePassword(accessToken, newPassword)
}

func (u *authUsecase) ExchangeCode(authCode, codeVerifier string) (*supabase.SessionResponse, error) {
	return u.authClient.ExchangeCodeForSession(authCode, codeVerifier)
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
			// Non-fatal: still return basic user info if settings lookup fails
			return result, nil
		}
	}

	return result, nil
}
