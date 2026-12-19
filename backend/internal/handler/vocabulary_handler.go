package handler

import (
	"strconv"

	"kindee-vocab-backend/internal/middleware"
	"kindee-vocab-backend/internal/model"
	"kindee-vocab-backend/internal/usecase"
	"kindee-vocab-backend/pkg/response"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type VocabularyHandler struct {
	uc usecase.VocabularyUsecase
}

func NewVocabularyHandler(uc usecase.VocabularyUsecase) *VocabularyHandler {
	return &VocabularyHandler{uc: uc}
}

func (h *VocabularyHandler) List(c *fiber.Ctx) error {
	userID := c.Locals(middleware.LocalUserID).(uuid.UUID)

	page, _ := strconv.Atoi(c.Query("page", "1"))
	pageSize, _ := strconv.Atoi(c.Query("page_size", "25"))

	filter := model.VocabularyFilter{
		UserID:    userID,
		Search:    c.Query("search", ""),
		Type:      c.Query("type", "all"),
		Memorized: c.Query("memorized", "all"),
		Sort:      c.Query("sort", "newest"),
		Page:      page,
		PageSize:  pageSize,
	}

	vocabs, total, err := h.uc.GetPaginated(filter)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}

	return response.OKWithMeta(c, vocabs, fiber.Map{
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

func (h *VocabularyHandler) ListAll(c *fiber.Ctx) error {
	userID := c.Locals(middleware.LocalUserID).(uuid.UUID)

	filter := model.VocabularyFilter{
		UserID:    userID,
		Search:    c.Query("search", ""),
		Type:      c.Query("type", "all"),
		Memorized: c.Query("memorized", "all"),
		Sort:      c.Query("sort", "newest"),
		HasV2V3:   c.Query("has_v2_v3") == "true",
	}

	vocabs, err := h.uc.GetAll(filter)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}

	return response.OK(c, vocabs)
}

func (h *VocabularyHandler) Create(c *fiber.Ctx) error {
	userID := c.Locals(middleware.LocalUserID).(uuid.UUID)

	var input usecase.CreateVocabularyInput
	if err := c.BodyParser(&input); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Invalid request body")
	}

	vocab, err := h.uc.Create(userID, input)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}

	return response.Created(c, vocab)
}

func (h *VocabularyHandler) Update(c *fiber.Ctx) error {
	userID := c.Locals(middleware.LocalUserID).(uuid.UUID)
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Invalid vocabulary ID")
	}

	var input usecase.UpdateVocabularyInput
	if err := c.BodyParser(&input); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Invalid request body")
	}

	vocab, err := h.uc.Update(id, userID, input)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}

	return response.OK(c, vocab)
}

func (h *VocabularyHandler) UpdateMemorized(c *fiber.Ctx) error {
	userID := c.Locals(middleware.LocalUserID).(uuid.UUID)
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Invalid vocabulary ID")
	}

	var body struct {
		Memorized bool `json:"memorized"`
	}
	if err := c.BodyParser(&body); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Invalid request body")
	}

	if err := h.uc.UpdateMemorized(id, userID, body.Memorized); err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}

	return response.OK(c, fiber.Map{"id": id, "memorized": body.Memorized})
}

func (h *VocabularyHandler) Delete(c *fiber.Ctx) error {
	userID := c.Locals(middleware.LocalUserID).(uuid.UUID)
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Invalid vocabulary ID")
	}

	if err := h.uc.Delete(id, userID); err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}

	return response.OK(c, fiber.Map{"deleted": true})
}

func (h *VocabularyHandler) BulkCreate(c *fiber.Ctx) error {
	userID := c.Locals(middleware.LocalUserID).(uuid.UUID)

	var body struct {
		Words []usecase.CreateVocabularyInput `json:"words"`
	}
	if err := c.BodyParser(&body); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Invalid request body")
	}

	result, err := h.uc.BulkCreate(userID, body.Words)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}
	return response.Created(c, result)
}

func (h *VocabularyHandler) ListWeak(c *fiber.Ctx) error {
	userID := c.Locals(middleware.LocalUserID).(uuid.UUID)
	limit, _ := strconv.Atoi(c.Query("limit", "30"))

	vocabs, err := h.uc.GetWeakOrDueWords(userID, limit)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
	return response.OK(c, vocabs)
}

func (h *VocabularyHandler) Review(c *fiber.Ctx) error {
	userID := c.Locals(middleware.LocalUserID).(uuid.UUID)
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Invalid vocabulary ID")
	}

	var body struct {
		Correct bool `json:"correct"`
	}
	if err := c.BodyParser(&body); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Invalid request body")
	}

	vocab, err := h.uc.RecordReview(id, userID, body.Correct)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}
	return response.OK(c, vocab)
}
