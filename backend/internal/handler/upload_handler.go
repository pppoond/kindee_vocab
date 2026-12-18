package handler

import (
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"time"

	"kindee-vocab-backend/internal/middleware"
	"kindee-vocab-backend/pkg/response"
	"kindee-vocab-backend/pkg/supabase"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type UploadHandler struct {
	storageClient *supabase.StorageClient
}

func NewUploadHandler(storageClient *supabase.StorageClient) *UploadHandler {
	return &UploadHandler{storageClient: storageClient}
}

func (h *UploadHandler) UploadImage(c *fiber.Ctx) error {
	accessToken, _ := c.Locals(middleware.LocalAccessToken).(string)

	fileHeader, err := c.FormFile("file")
	if err != nil || fileHeader == nil {
		return response.Error(c, fiber.StatusBadRequest, "Missing file")
	}
	if fileHeader.Size > 5*1024*1024 {
		return response.Error(c, fiber.StatusBadRequest, "File size must be less than 5MB")
	}

	folder := c.FormValue("folder", "blogs")
	if folder != "blogs" && folder != "tickets" {
		folder = "blogs"
	}

	f, err := fileHeader.Open()
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Failed to open uploaded file")
	}
	defer f.Close()

	data, err := io.ReadAll(f)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Failed to read uploaded file")
	}

	ext := strings.TrimLeft(filepath.Ext(fileHeader.Filename), ".")
	if ext == "" {
		ext = "png"
	}

	filePath := fmt.Sprintf("%s/%d_%s.%s", folder, time.Now().UnixMilli(), uuid.New().String()[:8], ext)
	publicURL, err := h.storageClient.Upload(filePath, fileHeader.Header.Get("Content-Type"), data, accessToken)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}

	return response.Created(c, fiber.Map{
		"url": publicURL,
	})
}
