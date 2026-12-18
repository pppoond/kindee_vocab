package supabase

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type StorageClient struct {
	baseURL        string
	anonKey        string
	serviceRoleKey string
	bucket         string
	httpClient     *http.Client
}

func NewStorageClient(baseURL, anonKey, serviceRoleKey, bucket string) *StorageClient {
	return &StorageClient{
		baseURL:        strings.TrimRight(baseURL, "/"),
		anonKey:        anonKey,
		serviceRoleKey: serviceRoleKey,
		bucket:         bucket,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (c *StorageClient) Upload(filePath string, contentType string, data []byte, userToken string) (string, error) {
	url := fmt.Sprintf("%s/storage/v1/object/%s/%s", c.baseURL, c.bucket, strings.TrimLeft(filePath, "/"))

	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(data))
	if err != nil {
		return "", err
	}

	token := userToken
	apiKey := c.anonKey
	if c.serviceRoleKey != "" {
		token = c.serviceRoleKey
		apiKey = c.serviceRoleKey
	}

	req.Header.Set("apikey", apiKey)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("cache-control", "3600")
	req.Header.Set("x-upsert", "false")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		respBody, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("storage upload failed (%d): %s", resp.StatusCode, string(respBody))
	}

	publicURL := fmt.Sprintf("%s/storage/v1/object/public/%s/%s", c.baseURL, c.bucket, strings.TrimLeft(filePath, "/"))
	return publicURL, nil
}

func (c *StorageClient) Delete(prefixes []string, userToken string) error {
	if len(prefixes) == 0 {
		return nil
	}

	url := fmt.Sprintf("%s/storage/v1/object/%s", c.baseURL, c.bucket)
	payload := map[string]interface{}{
		"prefixes": prefixes,
	}
	b, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	req, err := http.NewRequest(http.MethodDelete, url, bytes.NewReader(b))
	if err != nil {
		return err
	}

	token := userToken
	apiKey := c.anonKey
	if c.serviceRoleKey != "" {
		token = c.serviceRoleKey
		apiKey = c.serviceRoleKey
	}

	req.Header.Set("apikey", apiKey)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("storage delete failed (%d): %s", resp.StatusCode, string(respBody))
	}
	return nil
}
