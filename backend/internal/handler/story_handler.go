package handler

import (
	"errors"

	"kindee-vocab-backend/internal/usecase"
	"kindee-vocab-backend/pkg/response"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type StoryHandler struct {
	uc usecase.StoryUsecase
}

func NewStoryHandler(uc usecase.StoryUsecase) *StoryHandler {
	return &StoryHandler{uc: uc}
}

func (h *StoryHandler) ListPublished(c *fiber.Ctx) error {
	category := c.Query("category")
	level := c.Query("level")

	stories, err := h.uc.GetPublished(category, level)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
	return response.OK(c, stories)
}

func (h *StoryHandler) GetBySlug(c *fiber.Ctx) error {
	slug := c.Params("slug")
	story, err := h.uc.GetPublishedBySlug(slug)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return response.Error(c, fiber.StatusNotFound, "Story not found")
		}
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
	return response.OK(c, story)
}

func (h *StoryHandler) ListAllAdmin(c *fiber.Ctx) error {
	stories, err := h.uc.GetAll()
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
	return response.OK(c, stories)
}

func (h *StoryHandler) Create(c *fiber.Ctx) error {
	var input usecase.CreateStoryInput
	if err := c.BodyParser(&input); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Invalid request body")
	}

	story, err := h.uc.Create(input)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}
	return response.Created(c, story)
}

func (h *StoryHandler) Update(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Invalid story ID")
	}

	var input usecase.UpdateStoryInput
	if err := c.BodyParser(&input); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Invalid request body")
	}

	story, err := h.uc.Update(id, input)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return response.Error(c, fiber.StatusNotFound, "Story not found")
		}
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}
	return response.OK(c, story)
}

func (h *StoryHandler) Delete(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Invalid story ID")
	}

	if err := h.uc.Delete(id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return response.Error(c, fiber.StatusNotFound, "Story not found")
		}
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}
	return response.OK(c, fiber.Map{"deleted": true})
}
