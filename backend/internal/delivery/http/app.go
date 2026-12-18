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

	defaultCreatePerMinute   = 10
	verifyPerMinute          = 10
	defaultAPIReadPerMinute  = 120
	defaultAPIWritePerMinute = 30
	defaultMaxWSPerIP        = 20
	defaultMaxWSPerRoom      = 50
	defaultWSMsgRatePerSec   = 10
	defaultWSMsgBurst        = 20
)

type Options struct {
	// AllowedOrigins: Origin tambahan yang boleh membuka WebSocket. "*" mengizinkan semua.
	// Origin yang host-nya sama dengan Host request selalu diizinkan.
	AllowedOrigins []string
	// ProxyHeader: header IP klien dari reverse proxy tepercaya (contoh: X-Real-IP), kosong = pakai IP koneksi.
	ProxyHeader string
	// TrustedProxies: daftar IP/CIDR proxy yang dipercaya bila ProxyHeader dipakai.
	TrustedProxies []string
	// CreateLimitPerMinute: batas POST /notes per IP per menit. 0 = default (10).
	CreateLimitPerMinute int
	// APILimitPerMinute: override gabungan untuk read & write /api/v1/notes/* (kompatibel E2E/lama). 0 = pakai default terpisah.
	APILimitPerMinute int
	// APIReadLimitPerMinute: batas GET/HEAD /api/v1/notes/* per IP per menit. 0 = default (120, atau APILimitPerMinute).
	APIReadLimitPerMinute int
	// APIWriteLimitPerMinute: batas POST/PUT/PATCH/DELETE /api/v1/notes/* per IP per menit. 0 = default (30, atau APILimitPerMinute).
	APIWriteLimitPerMinute int
	// MaxWSConnsPerIP: batas koneksi WS aktif per IP. 0 = default (20).
	MaxWSConnsPerIP int
	// MaxWSConnsPerRoom: batas klien WS aktif per room. 0 = default (50).
	MaxWSConnsPerRoom int
	// WSMsgRatePerSec / WSMsgBurst: batas pesan WS per koneksi (token bucket). 0 = default (10/detik, burst 20).
	WSMsgRatePerSec int
	WSMsgBurst      int
	// VerifyLockoutThreshold / VerifyLockoutBase: konfigurasi exponential lockout /verify per slug.
	VerifyLockoutThreshold int
	VerifyLockoutBase      time.Duration
	// WSSigner: penanda tangan token WebSocket. Nil = buat baru dari env (mode dev/test).
	WSSigner *wstoken.Signer
}

// NewApp merakit aplikasi Fiber lengkap dengan middleware dan route.
func NewApp(uc *usecase.NoteUsecase, devices *usecase.DeviceUsecase, hub *ws.Hub, opts Options) *fiber.App {
	app := fiber.New(fiber.Config{
		AppName:                 "Notely API v1",
		BodyLimit:               maxBodyBytes,
		ProxyHeader:             opts.ProxyHeader,
		EnableTrustedProxyCheck: len(opts.TrustedProxies) > 0,
		TrustedProxies:          opts.TrustedProxies,
		ReadTimeout:             15 * time.Second,
		WriteTimeout:            15 * time.Second,
		IdleTimeout:             60 * time.Second,
		DisableStartupMessage:   true,
		ErrorHandler:            appErrorHandler,
	})
	app.Use(accessLog)
	// Frontend dilayani same-origin (nginx/Vite proxy), jadi CORS hanya aktif untuk origin yang didaftarkan.
	if len(opts.AllowedOrigins) > 0 {
		app.Use(cors.New(cors.Config{AllowOrigins: strings.Join(opts.AllowedOrigins, ",")}))
	}

	readLimit := opts.APIReadLimitPerMinute
	if readLimit <= 0 {
		if opts.APILimitPerMinute > 0 {
			readLimit = opts.APILimitPerMinute
		} else {
			readLimit = defaultAPIReadPerMinute
		}
	}
	writeLimit := opts.APIWriteLimitPerMinute
	if writeLimit <= 0 {
		if opts.APILimitPerMinute > 0 {
			writeLimit = opts.APILimitPerMinute
		} else {
			writeLimit = defaultAPIWritePerMinute
		}
	}
	readLimiter := rateLimit(readLimit, func(c *fiber.Ctx) string { return "r|" + c.IP() })
	writeLimiter := rateLimit(writeLimit, func(c *fiber.Ctx) string { return "w|" + c.IP() })
	app.Use("/api/v1/notes", func(c *fiber.Ctx) error {
		if c.Method() == fiber.MethodGet || c.Method() == fiber.MethodHead {
			return readLimiter(c)
		}
		return writeLimiter(c)
	})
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
