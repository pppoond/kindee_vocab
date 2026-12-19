package handler

import (
	"kindee-vocab-backend/internal/middleware"
	"kindee-vocab-backend/internal/usecase"
	"kindee-vocab-backend/pkg/response"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type PushHandler struct {
	uc usecase.PushUsecase
}

func NewPushHandler(uc usecase.PushUsecase) *PushHandler {
	return &PushHandler{uc: uc}
}

func (h *PushHandler) GetVAPIDPublicKey(c *fiber.Ctx) error {
	pubKey := h.uc.GetPublicKey()
	return response.OK(c, fiber.Map{
		"public_key": pubKey,
		"enabled":    pubKey != "",
	})
}

func (h *PushHandler) GetStatus(c *fiber.Ctx) error {
	userID := c.Locals(middleware.LocalUserID).(uuid.UUID)

	status, err := h.uc.GetStatus(userID)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
	return response.OK(c, status)
}

func (h *PushHandler) Subscribe(c *fiber.Ctx) error {
	userID := c.Locals(middleware.LocalUserID).(uuid.UUID)

	var input usecase.SubscribePushInput
	if err := c.BodyParser(&input); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Invalid request body")
	}
	if input.UserAgent == "" {
		input.UserAgent = c.Get("User-Agent")
	}

	if err := h.uc.Subscribe(userID, input); err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}
	return response.OK(c, fiber.Map{"subscribed": true})
}

func (h *PushHandler) Unsubscribe(c *fiber.Ctx) error {
	userID := c.Locals(middleware.LocalUserID).(uuid.UUID)

	var body struct {
		Endpoint string `json:"endpoint"`
	}
	if err := c.BodyParser(&body); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Invalid request body")
	}

	if err := h.uc.Unsubscribe(userID, body.Endpoint); err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}
	return response.OK(c, fiber.Map{"subscribed": false})
}

func (h *PushHandler) SendTest(c *fiber.Ctx) error {
	userID := c.Locals(middleware.LocalUserID).(uuid.UUID)

	sent, err := h.uc.SendTest(userID)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}
	return response.OK(c, fiber.Map{"sent": sent})
}
