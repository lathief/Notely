package http

import (
	"context"
	"errors"
	"time"

	"notely/internal/delivery/ws"
	"notely/internal/domain"
	"notely/internal/usecase"
	"notely/pkg/wstoken"

	"github.com/gofiber/contrib/websocket"
	"github.com/gofiber/fiber/v2"
)

type NoteHandler struct {
	uc     *usecase.NoteUsecase
	hub    *ws.Hub
	signer *wstoken.Signer
}

func RegisterRoutes(app *fiber.App, uc *usecase.NoteUsecase, hub *ws.Hub) {
	signer := wstoken.NewSigner(10 * time.Minute)
	h := &NoteHandler{uc: uc, hub: hub, signer: signer}

	api := app.Group("/api/v1/notes")
	api.Post("/", h.CreateNote)
	api.Get("/:slug", h.GetNote)
	api.Post("/:slug/verify", h.VerifyPassword)
	api.Put("/:edit_slug", h.UpdateNoteHTTP)
	api.Patch("/:edit_slug/settings", h.UpdateSettings)

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	// WebSocket Upgrade Middleware & Endpoint
	app.Use("/ws", func(c *fiber.Ctx) error {
		if websocket.IsWebSocketUpgrade(c) {
			return c.Next()
		}
		return fiber.ErrUpgradeRequired
	})
	app.Get("/ws/notes/:slug", websocket.New(h.ServeWebSocket))
}

func (h *NoteHandler) CreateNote(c *fiber.Ctx) error {
	note, err := h.uc.CreateNote(c.Context())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(note)
}

func (h *NoteHandler) GetNote(c *fiber.Ctx) error {
	slug := c.Params("slug")
	note, err := h.uc.GetBySlug(c.Context(), slug)
	if err != nil {
		if errors.Is(err, domain.ErrNoteNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Catatan tidak ditemukan"})
		}
		if errors.Is(err, domain.ErrNoteExpired) {
			return c.Status(fiber.StatusGone).JSON(fiber.Map{"error": "Catatan sudah kedaluwarsa"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	// State content hanya diberikan lewat WebSocket setelah password terverifikasi
	if note.IsProtected {
		note.Content = ""
	}
	return c.JSON(note)
}

func (h *NoteHandler) VerifyPassword(c *fiber.Ctx) error {
	slug := c.Params("slug")
	var req struct {
		Password string `json:"password"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid payload"})
	}

	ok, err := h.uc.VerifyPassword(c.Context(), slug, req.Password)
	if err != nil || !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Password salah"})
	}

	note, err := h.uc.GetBySlug(c.Context(), slug)
	if err != nil || note == nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Catatan tidak ditemukan"})
	}
	if note.IsProtected {
		note.Content = ""
	}
	return c.JSON(fiber.Map{
		"note":     note,
		"ws_token": h.signer.Sign(note.ID),
	})
}

func (h *NoteHandler) UpdateNoteHTTP(c *fiber.Ctx) error {
	editSlug := c.Params("edit_slug")
	note, err := h.uc.GetBySlug(c.Context(), editSlug)
	if err != nil || note.AccessMode != domain.AccessModeEdit {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "Akses ditolak"})
	}

	var req struct {
		Title   string `json:"title"`
		Content string `json:"content"`
		Version uint   `json:"version"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid payload"})
	}

	newVer, err := h.uc.SaveContent(c.Context(), note.ID, req.Title, req.Content, req.Version)
	if err != nil {
		if errors.Is(err, domain.ErrVersionConflict) {
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": "Konflik versi, silakan muat ulang"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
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
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid payload"})
	}

	ttl := req.TTLHours
	if ttl == nil {
		ttl = req.ExpiresInHours
	}

	if err := h.uc.UpdateSettings(c.Context(), editSlug, req.Password, ttl); err != nil {
		if errors.Is(err, domain.ErrNoteNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Catatan tidak ditemukan"})
		}
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"status": "SETTINGS_UPDATED"})
}

func (h *NoteHandler) ServeWebSocket(conn *websocket.Conn) {
	slug := conn.Params("slug")
	note, err := h.uc.GetBySlug(context.Background(), slug)
	if err != nil {
		_ = conn.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.ClosePolicyViolation, "note not available"))
		_ = conn.Close()
		return
	}

	// Catatan berpassword hanya bisa disinkronkan setelah password terverifikasi:
	// token diterbitkan oleh endpoint /verify dan berumur pendek.
	if note.IsProtected && !h.signer.Verify(conn.Query("token"), note.ID) {
		_ = conn.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.ClosePolicyViolation, "password required"))
		_ = conn.Close()
		return
	}

	conn.SetReadLimit(1 << 20)

	room := h.hub.GetOrCreateRoom(note)
	client := &ws.Client{
		Conn:       conn,
		AccessMode: note.AccessMode,
		Send:       make(chan []byte, 64),
	}

	room.Register(client)
	defer room.Unregister(client)

	// Writer goroutine
	go func() {
		for msg := range client.Send {
			if err := conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				break
			}
		}
	}()

	// Keep-alive: bila tidak ada pesan selama 60 detik, koneksi dianggap mati
	_ = conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	conn.SetPongHandler(func(string) error {
		return conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	})

	// Reader loop
	for {
		var incoming ws.WSMessage
		if err := conn.ReadJSON(&incoming); err != nil {
			break
		}
		_ = conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		if incoming.Type == "CONTENT_UPDATE" {
			title, _ := incoming.Payload["title"].(string)
			content, _ := incoming.Payload["content"].(string)
			senderID, _ := incoming.Payload["sender_id"].(string)
			room.HandleUpdate(client, title, content, senderID)
		}
	}
}
