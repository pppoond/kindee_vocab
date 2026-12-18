package handler

import (
	"io"
	"path/filepath"

	"kindee-vocab-backend/internal/middleware"
	"kindee-vocab-backend/internal/usecase"
	"kindee-vocab-backend/pkg/response"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type TicketHandler struct {
	uc usecase.TicketUsecase
}

func NewTicketHandler(uc usecase.TicketUsecase) *TicketHandler {
	return &TicketHandler{uc: uc}
}

func (h *TicketHandler) ListAllAdmin(c *fiber.Ctx) error {
	tickets, err := h.uc.GetAll()
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
	return response.OK(c, tickets)
}

func (h *TicketHandler) Create(c *fiber.Ctx) error {
	userID := c.Locals(middleware.LocalUserID).(uuid.UUID)
	accessToken, _ := c.Locals(middleware.LocalAccessToken).(string)

	input := usecase.CreateTicketInput{
		Title:       c.FormValue("title"),
		Type:        c.FormValue("type"),
		Description: c.FormValue("description"),
		UserToken:   accessToken,
	}

	// Fallback to JSON body if multipart form fields are empty
	if input.Title == "" && input.Type == "" && input.Description == "" {
		var body struct {
			Title       string `json:"title"`
			Type        string `json:"type"`
			Description string `json:"description"`
		}
		if err := c.BodyParser(&body); err == nil {
			input.Title = body.Title
			input.Type = body.Type
			input.Description = body.Description
		}
	}

	if fileHeader, err := c.FormFile("image"); err == nil && fileHeader != nil && fileHeader.Size > 0 {
		if fileHeader.Size > 5*1024*1024 {
			return response.Error(c, fiber.StatusBadRequest, "Image size should be less than 5MB")
		}
		f, err := fileHeader.Open()
		if err != nil {
			return response.Error(c, fiber.StatusBadRequest, "Failed to read uploaded image")
		}
		defer f.Close()

		data, err := io.ReadAll(f)
		if err != nil {
			return response.Error(c, fiber.StatusBadRequest, "Failed to read uploaded image")
		}

		input.ImageData = data
		input.ImageExt = filepath.Ext(fileHeader.Filename)
		input.ContentType = fileHeader.Header.Get("Content-Type")
	}

	ticket, err := h.uc.Create(userID, input)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}
	return response.Created(c, ticket)
}

func (h *TicketHandler) Resolve(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Invalid ticket ID")
	}

	if err := h.uc.Resolve(id); err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}
	return response.OK(c, fiber.Map{"resolved": true})
}

func (h *TicketHandler) Delete(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Invalid ticket ID")
	}
	accessToken, _ := c.Locals(middleware.LocalAccessToken).(string)

	if err := h.uc.Delete(id, accessToken); err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}
	return response.OK(c, fiber.Map{"deleted": true})
}
