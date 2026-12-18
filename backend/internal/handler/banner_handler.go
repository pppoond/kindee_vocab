package handler

import (
	"kindee-vocab-backend/internal/usecase"
	"kindee-vocab-backend/pkg/response"

	"github.com/gofiber/fiber/v2"
)

type BannerHandler struct {
	uc usecase.BannerUsecase
}

func NewBannerHandler(uc usecase.BannerUsecase) *BannerHandler {
	return &BannerHandler{uc: uc}
}

func (h *BannerHandler) ListByPosition(c *fiber.Ctx) error {
	position := c.Query("position", "")
	if position == "" {
		return response.Error(c, fiber.StatusBadRequest, "position query parameter is required")
	}

	banners, err := h.uc.GetActiveByPosition(position)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
	return response.OK(c, banners)
}
