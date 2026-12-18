package http

import (
	"errors"

	"github.com/gofiber/fiber/v2"
)

type errorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type errorEnvelope struct {
	Error errorDetail `json:"error"`
}

// apiError membawa status HTTP, kode mesin terstruktur, dan pesan ramah pengguna.
type apiError struct {
	Status  int
	Code    string
	Message string
}

func (e *apiError) Error() string { return e.Message }

func writeError(c *fiber.Ctx, status int, code, message string) error {
	return c.Status(status).JSON(errorEnvelope{
		Error: errorDetail{Code: code, Message: message},
	})
}

func statusToCode(status int) string {
	switch status {
	case fiber.StatusBadRequest:
		return "BAD_REQUEST"
	case fiber.StatusUnauthorized:
		return "UNAUTHORIZED"
	case fiber.StatusForbidden:
		return "FORBIDDEN"
	case fiber.StatusNotFound:
		return "NOT_FOUND"
	case fiber.StatusMethodNotAllowed:
		return "METHOD_NOT_ALLOWED"
	case fiber.StatusConflict:
		return "CONFLICT"
	case fiber.StatusGone:
		return "GONE"
	case fiber.StatusRequestEntityTooLarge:
		return "PAYLOAD_TOO_LARGE"
	case fiber.StatusUpgradeRequired:
		return "UPGRADE_REQUIRED"
	case fiber.StatusTooManyRequests:
		return "RATE_LIMITED"
	default:
		return "INTERNAL_ERROR"
	}
}

// appErrorHandler adalah Fiber ErrorHandler tunggal agar seluruh error (termasuk 404 rute tak dikenal,
// 413 BodyLimit, 403/426 middleware, dan error tak terduga 500) selalu dikembalikan dalam amplop JSON standar.
func appErrorHandler(c *fiber.Ctx, err error) error {
	var ae *apiError
	if errors.As(err, &ae) {
		return writeError(c, ae.Status, ae.Code, ae.Message)
	}

	var fe *fiber.Error
	if errors.As(err, &fe) {
		msg := fe.Message
		switch fe.Code {
		case fiber.StatusRequestEntityTooLarge:
			msg = "Judul atau isi catatan melebihi batas"
		case fiber.StatusNotFound:
			msg = "Endpoint tidak ditemukan"
		case fiber.StatusForbidden:
			msg = "Akses ditolak"
		}
		return writeError(c, fe.Code, statusToCode(fe.Code), msg)
	}

	return internalError(c, err)
}
