package http

import (
	"errors"
	"fmt"

	"notely/internal/domain"
	"notely/internal/usecase"

	"github.com/gofiber/fiber/v2"
)

type DeviceHandler struct {
	uc *usecase.DeviceUsecase
}

const devicesPerMinute = 120

func registerDeviceRoutes(app *fiber.App, uc *usecase.DeviceUsecase) {
	h := &DeviceHandler{uc: uc}
	api := app.Group("/api/v1/devices/me", rateLimit(devicesPerMinute, nil), requireDevice)
	api.Get("/notes", h.ListNotes)
	api.Delete("/notes/:note_id", h.RemoveNote)
	api.Post("/notes/:note_id/tags", h.AddTag)
	api.Delete("/notes/:note_id/tags/:tag", h.RemoveTag)
	api.Get("/tags", h.ListTags)
}

// requireDevice menolak permintaan tanpa X-Device-ID yang valid.
func requireDevice(c *fiber.Ctx) error {
	if deviceOf(c) == "" {
		return writeError(c, fiber.StatusBadRequest, "INVALID_DEVICE_ID", "Header X-Device-ID tidak ada atau tidak valid")
	}
	return c.Next()
}

func (h *DeviceHandler) ListNotes(c *fiber.Ctx) error {
	page, err := h.uc.List(c.Context(), deviceOf(c), domain.ListFilter{
		Tag:    c.Query("tag"),
		Query:  c.Query("q"),
		Limit:  c.QueryInt("limit", 0),
		Offset: c.QueryInt("offset", 0),
	})
	if err != nil {
		return failTag(c, err)
	}
	return c.JSON(page)
}

// failTag menulis respons untuk error tag/daftar yang dikenal, atau 500 generik untuk error lain.
func failTag(c *fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, domain.ErrInvalidTag):
		return writeError(c, fiber.StatusBadRequest, "INVALID_TAG", "Tag tidak valid: 1-32 karakter huruf, angka, '-' atau '_'")
	case errors.Is(err, domain.ErrQueryTooShort):
		return writeError(c, fiber.StatusBadRequest, "QUERY_TOO_SHORT", "Kata kunci minimal 2 huruf atau angka")
	case errors.Is(err, domain.ErrTooManyTags):
		return writeError(c, fiber.StatusConflict, "TOO_MANY_TAGS", fmt.Sprintf("Maksimal %d tag per catatan", domain.MaxTagsPerNote))
	case errors.Is(err, domain.ErrNotInList):
		return writeError(c, fiber.StatusNotFound, "NOT_IN_LIST", "Catatan tidak ada di daftar perangkat ini")
	}
	return internalError(c, err)
}

func (h *DeviceHandler) AddTag(c *fiber.Ctx) error {
	var req struct {
		Tag string `json:"tag"`
	}
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, fiber.StatusBadRequest, "INVALID_PAYLOAD", "Payload tidak valid")
	}
	tag, err := h.uc.AddTag(c.Context(), deviceOf(c), c.Params("note_id"), req.Tag)
	if err != nil {
		return failTag(c, err)
	}
	return c.JSON(fiber.Map{"tag": tag})
}

func (h *DeviceHandler) RemoveTag(c *fiber.Ctx) error {
	err := h.uc.RemoveTag(c.Context(), deviceOf(c), c.Params("note_id"), c.Params("tag"))
	if err != nil {
		return failTag(c, err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *DeviceHandler) ListTags(c *fiber.Ctx) error {
	tags, err := h.uc.ListTags(c.Context(), deviceOf(c))
	if err != nil {
		return internalError(c, err)
	}
	return c.JSON(fiber.Map{"tags": tags})
}

func (h *DeviceHandler) RemoveNote(c *fiber.Ctx) error {
	err := h.uc.Remove(c.Context(), deviceOf(c), c.Params("note_id"))
	switch {
	case errors.Is(err, domain.ErrNotInList):
		return writeError(c, fiber.StatusNotFound, "NOT_IN_LIST", "Catatan tidak ada di daftar perangkat ini")
	case err != nil:
		return internalError(c, err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}
