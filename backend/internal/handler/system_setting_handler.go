package handler

import (
	"kindee-vocab-backend/internal/usecase"
	"kindee-vocab-backend/pkg/response"

	"github.com/gofiber/fiber/v2"
)

type SystemSettingHandler struct {
	uc usecase.SystemSettingUsecase
}

func NewSystemSettingHandler(uc usecase.SystemSettingUsecase) *SystemSettingHandler {
	return &SystemSettingHandler{uc: uc}
}

func (h *SystemSettingHandler) GetPublic(c *fiber.Ctx) error {
	settings, err := h.uc.GetPublicSettingsMap()
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
	return response.OK(c, settings)
}
