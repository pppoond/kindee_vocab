package supabase

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type AuthClient struct {
	baseURL    string
	anonKey    string
	httpClient *http.Client
}

func NewAuthClient(baseURL, anonKey string) *AuthClient {
	return &AuthClient{
		baseURL: baseURL,
		anonKey: anonKey,
		httpClient: &http.Client{
			Timeout: 15 * time.Second,
		},
	}
}

type AuthUser struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	Role  string `json:"role,omitempty"`
}

type SessionResponse struct {
	AccessToken  string    `json:"access_token"`
	TokenType    string    `json:"token_type"`
	ExpiresIn    int       `json:"expires_in"`
	RefreshToken string    `json:"refresh_token"`
	User         *AuthUser `json:"user"`
}

type supabaseError struct {
	Error            string `json:"error"`
	ErrorDescription string `json:"error_description"`
	Message          string `json:"message"`
	Msg              string `json:"msg"`
}

func (e supabaseError) String() string {
	if e.ErrorDescription != "" {
		return e.ErrorDescription
	}
	if e.Message != "" {
		return e.Message
	}
	if e.Msg != "" {
		return e.Msg
	}
	if e.Error != "" {
		return e.Error
	}
	return "authentication error"
}

func (c *AuthClient) doRequest(method, path string, body interface{}, bearerToken string) ([]byte, int, error) {
	var reqBody io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, 0, err
		}
		reqBody = bytes.NewReader(b)
	}

	req, err := http.NewRequest(method, c.baseURL+path, reqBody)
	if err != nil {
		return nil, 0, err
	}

	req.Header.Set("apikey", c.anonKey)
	req.Header.Set("Content-Type", "application/json")
	if bearerToken != "" {
		req.Header.Set("Authorization", "Bearer "+bearerToken)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, err
	}

	return respBytes, resp.StatusCode, nil
}

func parseError(respBytes []byte, status int) error {
	var se supabaseError
	if err := json.Unmarshal(respBytes, &se); err == nil {
		return fmt.Errorf("%s", se.String())
	}
	return fmt.Errorf("supabase auth returned status %d", status)
}

func (c *AuthClient) SignInWithPassword(email, password string) (*SessionResponse, error) {
	payload := map[string]string{
		"email":    email,
		"password": password,
	}
	respBytes, status, err := c.doRequest(http.MethodPost, "/auth/v1/token?grant_type=password", payload, "")
	if err != nil {
		return nil, err
	}
	if status >= 400 {
		return nil, parseError(respBytes, status)
	}

	var session SessionResponse
	if err := json.Unmarshal(respBytes, &session); err != nil {
		return nil, err
	}
	return &session, nil
}

func (c *AuthClient) SignUp(email, password string) (*SessionResponse, error) {
	payload := map[string]string{
		"email":    email,
		"password": password,
	}
	respBytes, status, err := c.doRequest(http.MethodPost, "/auth/v1/signup", payload, "")
	if err != nil {
		return nil, err
	}
	if status >= 400 {
		return nil, parseError(respBytes, status)
	}

	var session SessionResponse
	if err := json.Unmarshal(respBytes, &session); err != nil {
		return nil, err
	}
	return &session, nil
}

func (c *AuthClient) RefreshToken(refreshToken string) (*SessionResponse, error) {
	payload := map[string]string{
		"refresh_token": refreshToken,
	}
	respBytes, status, err := c.doRequest(http.MethodPost, "/auth/v1/token?grant_type=refresh_token", payload, "")
	if err != nil {
		return nil, err
	}
	if status >= 400 {
		return nil, parseError(respBytes, status)
	}

	var session SessionResponse
	if err := json.Unmarshal(respBytes, &session); err != nil {
		return nil, err
	}
	return &session, nil
}

func (c *AuthClient) SignOut(accessToken string) error {
	respBytes, status, err := c.doRequest(http.MethodPost, "/auth/v1/logout", nil, accessToken)
	if err != nil {
		return err
	}
	if status >= 400 {
		return parseError(respBytes, status)
	}
	return nil
}

func (c *AuthClient) GetUser(accessToken string) (*AuthUser, error) {
	respBytes, status, err := c.doRequest(http.MethodGet, "/auth/v1/user", nil, accessToken)
	if err != nil {
		return nil, err
	}
	if status >= 400 {
		return nil, parseError(respBytes, status)
	}

	var user AuthUser
	if err := json.Unmarshal(respBytes, &user); err != nil {
		return nil, err
	}
	return &user, nil
}

func (c *AuthClient) RecoverPassword(email, redirectTo string) error {
	path := "/auth/v1/recover"
	if redirectTo != "" {
		path = fmt.Sprintf("/auth/v1/recover?redirect_to=%s", redirectTo)
	}
	payload := map[string]string{
		"email": email,
	}
	respBytes, status, err := c.doRequest(http.MethodPost, path, payload, "")
	if err != nil {
		return err
	}
	if status >= 400 {
		return parseError(respBytes, status)
	}
	return nil
}

func (c *AuthClient) UpdatePassword(accessToken, newPassword string) error {
	payload := map[string]string{
		"password": newPassword,
	}
	respBytes, status, err := c.doRequest(http.MethodPut, "/auth/v1/user", payload, accessToken)
	if err != nil {
		return err
	}
	if status >= 400 {
		return parseError(respBytes, status)
	}
	return nil
}

func (c *AuthClient) ExchangeCodeForSession(authCode, codeVerifier string) (*SessionResponse, error) {
	payload := map[string]string{
		"auth_code":     authCode,
		"code_verifier": codeVerifier,
	}
	respBytes, status, err := c.doRequest(http.MethodPost, "/auth/v1/token?grant_type=pkce", payload, "")
	if err != nil {
		return nil, err
	}
	if status >= 400 {
		return nil, parseError(respBytes, status)
	}

	var session SessionResponse
	if err := json.Unmarshal(respBytes, &session); err != nil {
		return nil, err
	}
	return &session, nil
}

type GenerateLinkResponse struct {
	ActionLink  string `json:"action_link"`
	HashedToken string `json:"hashed_token"`
}

// GenerateRecoveryLink calls Supabase Admin API to create a recovery link/token without sending Supabase's default email.
func (c *AuthClient) GenerateRecoveryLink(serviceRoleKey, email, redirectTo string) (*GenerateLinkResponse, error) {
	payload := map[string]interface{}{
		"type":  "recovery",
		"email": email,
	}
	if redirectTo != "" {
		payload["redirect_to"] = redirectTo
	}

	b, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest(http.MethodPost, c.baseURL+"/auth/v1/admin/generate_link", bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	req.Header.Set("apikey", serviceRoleKey)
	req.Header.Set("Authorization", "Bearer "+serviceRoleKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		return nil, parseError(respBytes, resp.StatusCode)
	}

	var result GenerateLinkResponse
	if err := json.Unmarshal(respBytes, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// VerifyRecoveryToken exchanges a Supabase recovery token_hash for an active session.
func (c *AuthClient) VerifyRecoveryToken(tokenHash string) (*SessionResponse, error) {
	payload := map[string]string{
		"type":       "recovery",
		"token_hash": tokenHash,
	}
	respBytes, status, err := c.doRequest(http.MethodPost, "/auth/v1/verify", payload, "")
	if err != nil {
		return nil, err
	}
	if status >= 400 {
		return nil, parseError(respBytes, status)
	}

	var session SessionResponse
	if err := json.Unmarshal(respBytes, &session); err != nil {
		return nil, err
	}
	return &session, nil
}
