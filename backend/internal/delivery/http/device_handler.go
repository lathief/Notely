package http

import (
	"errors"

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
}

// requireDevice menolak permintaan tanpa X-Device-ID yang valid.
func requireDevice(c *fiber.Ctx) error {
	if deviceOf(c) == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Header X-Device-ID tidak ada atau tidak valid"})
	}
	return c.Next()
}

func (h *DeviceHandler) ListNotes(c *fiber.Ctx) error {
	page, err := h.uc.List(c.Context(), deviceOf(c), domain.ListFilter{
		Limit:  c.QueryInt("limit", 0),
		Offset: c.QueryInt("offset", 0),
	})
	if err != nil {
		return internalError(c, err)
	}
	return c.JSON(page)
}

func (h *DeviceHandler) RemoveNote(c *fiber.Ctx) error {
	err := h.uc.Remove(c.Context(), deviceOf(c), c.Params("note_id"))
	switch {
	case errors.Is(err, domain.ErrNotInList):
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Catatan tidak ada di daftar perangkat ini"})
	case err != nil:
		return internalError(c, err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}
