package handler

import (
	"kindee-vocab-backend/internal/middleware"
	"kindee-vocab-backend/internal/usecase"
	"kindee-vocab-backend/pkg/response"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type UserSettingHandler struct {
	uc usecase.UserSettingUsecase
}

func NewUserSettingHandler(uc usecase.UserSettingUsecase) *UserSettingHandler {
	return &UserSettingHandler{uc: uc}
}

func (h *UserSettingHandler) Get(c *fiber.Ctx) error {
	userID := c.Locals(middleware.LocalUserID).(uuid.UUID)

	setting, err := h.uc.GetByUserID(userID)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
	return response.OK(c, setting)
}

func (h *UserSettingHandler) Update(c *fiber.Ctx) error {
	userID := c.Locals(middleware.LocalUserID).(uuid.UUID)

	var body struct {
		WordSortOrder string `json:"word_sort_order"`
	}
	if err := c.BodyParser(&body); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Invalid request body")
	}

	if err := h.uc.UpdateSortOrder(userID, body.WordSortOrder); err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}

	return response.OK(c, fiber.Map{"word_sort_order": body.WordSortOrder})
}
