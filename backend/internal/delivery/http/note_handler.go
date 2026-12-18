package http

import (
	"context"
	"errors"
	"log/slog"
	"math"
	"strconv"
	"strings"
	"time"

	"notely/internal/delivery/ws"
	"notely/internal/domain"
	"notely/internal/usecase"
	"notely/pkg/wstoken"

	"github.com/gofiber/contrib/websocket"
	"github.com/gofiber/fiber/v2"
)

const (
	wsSubprotocolBase        = "notely"
	wsSubprotocolTokenPrefix = "notely-token."
	wsAuthTimeout            = 5 * time.Second
)

type NoteHandler struct {
	uc          *usecase.NoteUsecase
	session     *usecase.NoteSessionService
	devices     *usecase.DeviceUsecase
	hub         *ws.Hub
	signer      *wstoken.Signer
	lockout     *verifyLockout
	connTracker *wsConnTracker
	maxPerRoom  int
	wsMsgRate   int
	wsMsgBurst  int
}

// touch mencatat catatan ke daftar perangkat. Kegagalan hanya dicatat di log: catatan tetap harus bisa dibuka.
func (h *NoteHandler) touch(c *fiber.Ctx, note *domain.Note) {
	id := deviceOf(c)
	if id == "" {
		return
	}
	if err := h.devices.Touch(c.Context(), id, note); err != nil {
		slog.Warn("gagal mencatat catatan ke daftar perangkat", "err", err)
	}
}

func RegisterRoutes(app *fiber.App, uc *usecase.NoteUsecase, devices *usecase.DeviceUsecase, hub *ws.Hub, opts Options) {
	signer := opts.WSSigner
	if signer == nil {
		signer = wstoken.NewSigner(10 * time.Minute)
	}
	var session *usecase.NoteSessionService
	if hub != nil {
		session = hub.SessionService()
	} else {
		session = usecase.NewNoteSessionService(uc)
	}
	maxPerIP := opts.MaxWSConnsPerIP
	if maxPerIP <= 0 {
		maxPerIP = defaultMaxWSPerIP
	}
	maxPerRoom := opts.MaxWSConnsPerRoom
	if maxPerRoom <= 0 {
		maxPerRoom = defaultMaxWSPerRoom
	}
	wsRate := opts.WSMsgRatePerSec
	if wsRate <= 0 {
		wsRate = defaultWSMsgRatePerSec
	}
	wsBurst := opts.WSMsgBurst
	if wsBurst <= 0 {
		wsBurst = defaultWSMsgBurst
	}
	h := &NoteHandler{
		uc:          uc,
		session:     session,
		devices:     devices,
		hub:         hub,
		signer:      signer,
		lockout:     newVerifyLockout(opts.VerifyLockoutThreshold, opts.VerifyLockoutBase),
		connTracker: newWSConnTracker(maxPerIP),
		maxPerRoom:  maxPerRoom,
		wsMsgRate:   wsRate,
		wsMsgBurst:  wsBurst,
	}

	api := app.Group("/api/v1/notes")
	createLimit := opts.CreateLimitPerMinute
	if createLimit <= 0 {
		createLimit = defaultCreatePerMinute
	}
	api.Post("/", rateLimit(createLimit, nil), h.CreateNote)
	api.Get("/:slug", h.GetNote)
	// Batas per IP+slug agar brute-force password satu catatan tetap dibatasi
	api.Post("/:slug/verify", rateLimit(verifyPerMinute, func(c *fiber.Ctx) string { return c.IP() + "|" + c.Params("slug") }), h.VerifyPassword)
	api.Put("/:edit_slug", h.UpdateNoteHTTP)
	api.Patch("/:edit_slug/settings", h.UpdateSettings)

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	// WebSocket Upgrade Middleware & Endpoint
	app.Use("/ws", func(c *fiber.Ctx) error {
		if !originAllowed(c.Get(fiber.HeaderOrigin), c.Get(fiber.HeaderHost), opts.AllowedOrigins) {
			return fiber.ErrForbidden
		}
		if websocket.IsWebSocketUpgrade(c) {
			c.Locals("ws_client_ip", c.IP())
			if tok := extractSubprotocolToken(c.Get("Sec-WebSocket-Protocol")); tok != "" {
				c.Locals("ws_token", tok)
			}
			return c.Next()
		}
		return fiber.ErrUpgradeRequired
	})
	app.Get("/ws/notes/:slug", websocket.New(h.ServeWebSocket, websocket.Config{
		Subprotocols: []string{wsSubprotocolBase},
	}))
}

func extractSubprotocolToken(header string) string {
	for _, part := range strings.Split(header, ",") {
		p := strings.TrimSpace(part)
		if strings.HasPrefix(p, wsSubprotocolTokenPrefix) {
			return strings.TrimPrefix(p, wsSubprotocolTokenPrefix)
		}
	}
	return ""
}

func (h *NoteHandler) CreateNote(c *fiber.Ctx) error {
	note, err := h.uc.CreateNote(c.Context())
	if err != nil {
		return internalError(c, err)
	}
	h.touch(c, note)
	return c.Status(fiber.StatusCreated).JSON(note)
}

func (h *NoteHandler) GetNote(c *fiber.Ctx) error {
	slug := c.Params("slug")
	note, err := h.uc.GetBySlug(c.Context(), slug)
	if err != nil {
		if errors.Is(err, domain.ErrNoteNotFound) {
			return writeError(c, fiber.StatusNotFound, "NOTE_NOT_FOUND", "Catatan tidak ditemukan")
		}
		if errors.Is(err, domain.ErrNoteExpired) {
			return writeError(c, fiber.StatusGone, "NOTE_EXPIRED", "Catatan sudah kedaluwarsa")
		}
		return internalError(c, err)
	}

	// State content hanya diberikan lewat WebSocket setelah password terverifikasi
	if note.IsProtected {
		note.Content = ""
	} else {
		// Catatan berpassword baru dicatat setelah /verify berhasil
		h.touch(c, note)
	}
	return c.JSON(note)
}

func (h *NoteHandler) VerifyPassword(c *fiber.Ctx) error {
	slug := c.Params("slug")
	if rem := h.lockout.Remaining(slug); rem > 0 {
		secs := int(math.Ceil(rem.Seconds()))
		if secs < 1 {
			secs = 1
		}
		c.Set(fiber.HeaderRetryAfter, strconv.Itoa(secs))
		return writeError(c, fiber.StatusTooManyRequests, "RATE_LIMITED", "Terlalu banyak percobaan password gagal, coba lagi nanti")
	}

	var req struct {
		Password string `json:"password"`
	}
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, fiber.StatusBadRequest, "INVALID_PAYLOAD", "Payload tidak valid")
	}

	ok, err := h.uc.VerifyPassword(c.Context(), slug, req.Password)
	if err != nil || !ok {
		if err != nil && !errors.Is(err, domain.ErrNoteNotFound) && !errors.Is(err, domain.ErrNoteExpired) {
			return internalError(c, err)
		}
		h.lockout.RecordFailure(slug)
		return writeError(c, fiber.StatusUnauthorized, "INVALID_PASSWORD", "Password salah")
	}
	h.lockout.Reset(slug)

	note, err := h.uc.GetBySlug(c.Context(), slug)
	if err != nil || note == nil {
		if err != nil && !errors.Is(err, domain.ErrNoteNotFound) && !errors.Is(err, domain.ErrNoteExpired) {
			return internalError(c, err)
		}
		return writeError(c, fiber.StatusNotFound, "NOTE_NOT_FOUND", "Catatan tidak ditemukan")
	}
	h.touch(c, note)
	if note.IsProtected {
		note.Content = ""
	}
	return c.JSON(fiber.Map{
		"note":     note,
		"ws_token": h.signer.SignForVersion(note.ID, wstoken.PasswordVersion(note.PasswordHash)),
	})
}

func (h *NoteHandler) UpdateNoteHTTP(c *fiber.Ctx) error {
	editSlug := c.Params("edit_slug")
	note, err := h.uc.GetBySlug(c.Context(), editSlug)
	if err != nil {
		if errors.Is(err, domain.ErrNoteNotFound) {
			return writeError(c, fiber.StatusNotFound, "NOTE_NOT_FOUND", "Catatan tidak ditemukan")
		}
		if errors.Is(err, domain.ErrNoteExpired) {
			return writeError(c, fiber.StatusGone, "NOTE_EXPIRED", "Catatan sudah kedaluwarsa")
		}
		return internalError(c, err)
	}
	if note.AccessMode != domain.AccessModeEdit {
		return writeError(c, fiber.StatusForbidden, "FORBIDDEN", "Akses ditolak")
	}

	var req struct {
		Title   string `json:"title"`
		Content string `json:"content"`
		Version uint   `json:"version"`
	}
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, fiber.StatusBadRequest, "INVALID_PAYLOAD", "Payload tidak valid")
	}

	newVer, err := h.session.SaveFromHTTP(c.Context(), note.ID, req.Title, req.Content, req.Version)
	if err != nil {
		if errors.Is(err, domain.ErrVersionConflict) {
			return writeError(c, fiber.StatusConflict, "VERSION_CONFLICT", "Konflik versi, silakan muat ulang")
		}
		if errors.Is(err, domain.ErrTitleTooLong) || errors.Is(err, domain.ErrContentTooLarge) {
			return writeError(c, fiber.StatusRequestEntityTooLarge, "PAYLOAD_TOO_LARGE", "Judul atau isi catatan melebihi batas")
		}
		return internalError(c, err)
	}
	return c.JSON(fiber.Map{"version": newVer, "status": "SAVED"})
}

func (h *NoteHandler) UpdateSettings(c *fiber.Ctx) error {
	editSlug := c.Params("edit_slug")
	var req struct {
		Password *string `json:"password"`
		TTLHours *int    `json:"ttl_hours"`
		// Alias sesuai kontrak API
		ExpiresInHours *int `json:"expires_in_hours"`
	}
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, fiber.StatusBadRequest, "INVALID_PAYLOAD", "Payload tidak valid")
	}

	ttl := req.TTLHours
	if ttl == nil {
		ttl = req.ExpiresInHours
	}

	if err := h.uc.UpdateSettings(c.Context(), editSlug, req.Password, ttl); err != nil {
		switch {
		case errors.Is(err, domain.ErrNoteNotFound):
			return writeError(c, fiber.StatusNotFound, "NOTE_NOT_FOUND", "Catatan tidak ditemukan")
		case errors.Is(err, domain.ErrNoteExpired):
			return writeError(c, fiber.StatusGone, "NOTE_EXPIRED", "Catatan sudah kedaluwarsa")
		case errors.Is(err, domain.ErrUnauthorized):
			return writeError(c, fiber.StatusForbidden, "FORBIDDEN", "Akses ditolak")
		case errors.Is(err, domain.ErrInvalidPasswordLength):
			return writeError(c, fiber.StatusBadRequest, "INVALID_PASSWORD_LENGTH", "Password harus 8 hingga 72 byte")
		case errors.Is(err, domain.ErrInvalidTTL):
			return writeError(c, fiber.StatusBadRequest, "INVALID_TTL", "ttl_hours harus 0 atau antara 1 hingga 8760 jam")
		}
		return internalError(c, err)
	}
	if updated, err := h.uc.GetBySlug(c.Context(), editSlug); err == nil {
		h.session.NotifySettingsChanged(updated.ID, req.Password != nil, updated.ExpiresAt)
	}
	return c.JSON(fiber.Map{"status": "SETTINGS_UPDATED"})
}

const (
	wsPingInterval = 25 * time.Second
	wsReadTimeout  = 60 * time.Second
)

func (h *NoteHandler) ServeWebSocket(conn *websocket.Conn) {
	clientIP, _ := conn.Locals("ws_client_ip").(string)
	if clientIP == "" {
		clientIP = conn.RemoteAddr().String()
	}
	if !h.connTracker.Acquire(clientIP) {
		_ = conn.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.ClosePolicyViolation, "too many connections"))
		_ = conn.Close()
		return
	}
	defer h.connTracker.Release(clientIP)

	slug := conn.Params("slug")
	note, err := h.uc.GetBySlug(context.Background(), slug)
	if err != nil {
		_ = conn.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.ClosePolicyViolation, "note not available"))
		_ = conn.Close()
		return
	}

	conn.SetReadLimit(maxBodyBytes)

	// Catatan berpassword hanya bisa disinkronkan setelah password terverifikasi:
	// dukung token via Sec-WebSocket-Protocol (utama), query string (kompatibilitas lama), atau pesan AUTH pertama.
	if note.IsProtected {
		pwVer := wstoken.PasswordVersion(note.PasswordHash)
		tok, _ := conn.Locals("ws_token").(string)
		if tok == "" {
			tok = conn.Query("token")
		}
		if tok == "" {
			_ = conn.SetReadDeadline(time.Now().Add(wsAuthTimeout))
			var authMsg ws.WSMessage
			if err := conn.ReadJSON(&authMsg); err == nil && authMsg.Type == "AUTH" {
				tok, _ = authMsg.Payload["token"].(string)
			}
		}
		if !h.signer.VerifyForVersion(tok, note.ID, pwVer) {
			_ = conn.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.ClosePolicyViolation, "password required"))
			_ = conn.Close()
			return
		}
	}

	room := h.hub.GetOrCreateRoom(note)
	client := &ws.Client{
		Conn:       conn,
		AccessMode: note.AccessMode,
		Send:       make(chan []byte, 64),
	}

	if !room.TryRegister(client, h.maxPerRoom) {
		_ = conn.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.ClosePolicyViolation, "room full"))
		_ = conn.Close()
		return
	}

	// Writer goroutine + heartbeat ping tiap 25 detik agar koneksi baca-saja tidak diputus.
	// Handler baru boleh return setelah writer selesai, karena conn dikembalikan ke pool oleh Fiber.
	writerDone := make(chan struct{})
	go func() {
		defer close(writerDone)
		pingTicker := time.NewTicker(wsPingInterval)
		defer pingTicker.Stop()
		for {
			select {
			case msg, ok := <-client.Send:
				if !ok {
					return
				}
				_ = conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
				if err := conn.WriteMessage(websocket.TextMessage, msg); err != nil {
					return
				}
			case <-pingTicker.C:
				_ = conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
				if err := conn.WriteMessage(websocket.PingMessage, nil); err != nil {
					return
				}
			}
		}
	}()
	defer func() {
		room.Unregister(client) // menutup client.Send sehingga writer berhenti
		<-writerDone
	}()

	// Keep-alive: bila tidak ada pesan/pong selama 60 detik, koneksi dianggap mati
	_ = conn.SetReadDeadline(time.Now().Add(wsReadTimeout))
	conn.SetPongHandler(func(string) error {
		return conn.SetReadDeadline(time.Now().Add(wsReadTimeout))
	})

	// Reader loop dengan token-bucket rate limiter per koneksi
	msgLimiter := newTokenBucket(h.wsMsgRate, h.wsMsgBurst)
	for {
		var incoming ws.WSMessage
		if err := conn.ReadJSON(&incoming); err != nil {
			break
		}
		_ = conn.SetReadDeadline(time.Now().Add(wsReadTimeout))
		if !msgLimiter.Allow() {
			_ = conn.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.ClosePolicyViolation, "rate limit exceeded"), time.Now().Add(time.Second))
			return
		}
		if room.IsExpired() {
			_ = conn.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseGoingAway, "note expired"), time.Now().Add(time.Second))
			return
		}
		if incoming.Type == "CONTENT_UPDATE" {
			title, _ := incoming.Payload["title"].(string)
			content, _ := incoming.Payload["content"].(string)
			senderID, _ := incoming.Payload["sender_id"].(string)
			if domain.ValidateNoteInput(title, content) != nil {
				// WriteControl aman dipanggil bersamaan dengan writer goroutine
				_ = conn.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseMessageTooBig, "payload too large"), time.Now().Add(time.Second))
				return
			}
			room.HandleUpdate(client, title, content, senderID)
		}
	}
}
