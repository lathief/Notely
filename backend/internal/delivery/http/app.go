package http

import (
	"errors"
	"log/slog"
	"net/url"
	"strings"
	"time"

	"notely/internal/delivery/ws"
	"notely/internal/domain"
	"notely/internal/usecase"
	"notely/pkg/wstoken"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/limiter"
)

const (
	// Batas body = isi maksimum + ruang untuk escape JSON dan field lain.
	maxBodyBytes = 2*domain.MaxContentBytes + 4096

	defaultCreatePerMinute = 10
	verifyPerMinute        = 10
	defaultAPIPerMinute    = 60
)

type Options struct {
	// AllowedOrigins: Origin tambahan yang boleh membuka WebSocket. "*" mengizinkan semua.
	// Origin yang host-nya sama dengan Host request selalu diizinkan.
	AllowedOrigins []string
	// ProxyHeader: header IP klien dari reverse proxy tepercaya (contoh: X-Real-IP), kosong = pakai IP koneksi.
	ProxyHeader string
	// CreateLimitPerMinute: batas POST /notes per IP per menit. 0 = default (10).
	CreateLimitPerMinute int
	// APILimitPerMinute: batas semua /api/v1/notes/* per IP per menit. 0 = default (60).
	APILimitPerMinute int
	// WSSigner: penanda tangan token WebSocket. Nil = buat baru dari env (mode dev/test).
	WSSigner *wstoken.Signer
}

// NewApp merakit aplikasi Fiber lengkap dengan middleware dan route.
func NewApp(uc *usecase.NoteUsecase, devices *usecase.DeviceUsecase, hub *ws.Hub, opts Options) *fiber.App {
	app := fiber.New(fiber.Config{
		AppName:               "Notely API v1",
		BodyLimit:             maxBodyBytes,
		ProxyHeader:           opts.ProxyHeader,
		DisableStartupMessage: true,
		ErrorHandler:          appErrorHandler,
	})
	app.Use(accessLog)
	// Frontend dilayani same-origin (nginx/Vite proxy), jadi CORS hanya aktif untuk origin yang didaftarkan.
	if len(opts.AllowedOrigins) > 0 {
		app.Use(cors.New(cors.Config{AllowOrigins: strings.Join(opts.AllowedOrigins, ",")}))
	}
	apiLimit := opts.APILimitPerMinute
	if apiLimit <= 0 {
		apiLimit = defaultAPIPerMinute
	}
	app.Use("/api/v1/notes", rateLimit(apiLimit, nil))
	app.Use("/api/v1", deviceIDMiddleware)
	registerDeviceRoutes(app, devices)
	RegisterRoutes(app, uc, devices, hub, opts)
	return app
}

const (
	deviceHeader = "X-Device-ID"
	deviceKey    = "device_id"
)

// deviceIDMiddleware menyimpan device ID yang valid di Locals. Header yang tidak valid diperlakukan seperti tidak ada,
// jadi endpoint catatan tetap berfungsi dan hanya endpoint /devices yang menolaknya.
func deviceIDMiddleware(c *fiber.Ctx) error {
	if raw := c.Get(deviceHeader); raw != "" {
		if id, err := domain.NormalizeDeviceID(raw); err == nil {
			c.Locals(deviceKey, id)
		}
	}
	return c.Next()
}

func deviceOf(c *fiber.Ctx) string {
	id, _ := c.Locals(deviceKey).(string)
	return id
}

// accessLog sengaja memakai c.Path() (tanpa query) agar token WebSocket tidak masuk log.
func accessLog(c *fiber.Ctx) error {
	start := time.Now()
	err := c.Next()
	status := c.Response().StatusCode()
	if err != nil { // error handler Fiber baru menulis status setelah middleware selesai
		status = fiber.StatusInternalServerError
		var ae *apiError
		var fe *fiber.Error
		if errors.As(err, &ae) {
			status = ae.Status
		} else if errors.As(err, &fe) {
			status = fe.Code
		}
	}
	slog.Info("http",
		"method", c.Method(),
		"path", c.Path(),
		"status", status,
		"ms", time.Since(start).Milliseconds(),
		"ip", c.IP(),
	)
	return err
}

func rateLimit(max int, key func(*fiber.Ctx) string) fiber.Handler {
	return limiter.New(limiter.Config{
		Max:          max,
		Expiration:   time.Minute,
		KeyGenerator: key,
		LimitReached: func(c *fiber.Ctx) error {
			c.Set(fiber.HeaderRetryAfter, "60")
			return writeError(c, fiber.StatusTooManyRequests, "RATE_LIMITED", "Terlalu banyak permintaan, coba lagi nanti")
		},
	})
}

// originAllowed: tanpa header Origin (klien non-browser) diizinkan; selain itu Origin harus sama host
// dengan request atau masuk daftar allowed.
func originAllowed(origin, host string, allowed []string) bool {
	if origin == "" {
		return true
	}
	for _, a := range allowed {
		if a == "*" || strings.EqualFold(a, origin) {
			return true
		}
	}
	u, err := url.Parse(origin)
	return err == nil && strings.EqualFold(u.Host, host)
}

func internalError(c *fiber.Ctx, err error) error {
	slog.Error("internal error", "path", c.Path(), "err", err)
	return writeError(c, fiber.StatusInternalServerError, "INTERNAL_ERROR", "Terjadi kesalahan pada server")
}
