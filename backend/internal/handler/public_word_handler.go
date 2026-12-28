package handler

import (
	"strconv"
	"strings"

	"kindee-vocab-backend/internal/usecase"
	"kindee-vocab-backend/pkg/response"

	"github.com/gofiber/fiber/v2"
)

type PublicWordHandler struct {
	uc usecase.PublicWordUsecase
}

func NewPublicWordHandler(uc usecase.PublicWordUsecase) *PublicWordHandler {
	return &PublicWordHandler{uc: uc}
}

func (h *PublicWordHandler) GetTags(c *fiber.Ctx) error {
	tags, err := h.uc.GetTags()
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
	return response.OK(c, tags)
}

func (h *PublicWordHandler) GetWords(c *fiber.Ctx) error {
	category := c.Query("category", "")
	hasV2V3 := c.Query("has_v2_v3") == "true"
	cefrLevel := c.Query("cefr_level", "")
	limit, _ := strconv.Atoi(c.Query("limit", "0"))

	words, err := h.uc.GetWords(category, hasV2V3, cefrLevel, limit)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
	return response.OK(c, words)
}

func (h *PublicWordHandler) LookupWord(c *fiber.Ctx) error {
	word := strings.Clone(c.Query("word", ""))
	if word == "" {
		return response.Error(c, fiber.StatusBadRequest, "word query parameter is required")
	}

	result, err := h.uc.LookupWord(word)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}
	return response.OK(c, result)
}
