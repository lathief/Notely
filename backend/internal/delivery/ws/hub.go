package ws

import (
	"context"
	"sync"
	"time"

	"notely/internal/domain"
	"notely/internal/usecase"

	"github.com/gofiber/contrib/websocket"
)

const (
	defaultDebounceDelay   = 2 * time.Second
	defaultRetryBaseDelay  = 500 * time.Millisecond
	defaultMaxFlushRetries = 5
	defaultFlushTimeout    = 5 * time.Second
)

// HubConfig mengatur parameter timer/retry untuk Room (dipakai pula oleh unit test agar cepat).
type HubConfig struct {
	DebounceDelay   time.Duration
	RetryBaseDelay  time.Duration
	MaxFlushRetries int
	FlushTimeout    time.Duration
}

// Hub mengelola seluruh Room aktif secara thread-safe.
type Hub struct {
	rooms   map[string]*Room
	mu      sync.RWMutex
	session *usecase.NoteSessionService
	cfg     HubConfig
}

func NewHub(uc *usecase.NoteUsecase) *Hub {
	return NewHubWithConfig(uc, HubConfig{})
}

func NewHubWithConfig(uc *usecase.NoteUsecase, cfg HubConfig) *Hub {
	if cfg.DebounceDelay <= 0 {
		cfg.DebounceDelay = defaultDebounceDelay
	}
	if cfg.RetryBaseDelay <= 0 {
		cfg.RetryBaseDelay = defaultRetryBaseDelay
	}
	if cfg.MaxFlushRetries <= 0 {
		cfg.MaxFlushRetries = defaultMaxFlushRetries
	}
	if cfg.FlushTimeout <= 0 {
		cfg.FlushTimeout = defaultFlushTimeout
	}
	session := usecase.NewNoteSessionService(uc)
	h := &Hub{
		rooms:   make(map[string]*Room),
		session: session,
		cfg:     cfg,
	}
	session.SetObserver(h)
	return h
}

// SessionService mengembalikan koordinator sesi bersama untuk HTTP PUT/PATCH dan WS Room.
func (h *Hub) SessionService() *usecase.NoteSessionService {
	return h.session
}

func (h *Hub) GetOrCreateRoom(note *domain.Note) *Room {
	h.mu.Lock()
	defer h.mu.Unlock()

	if room, exists := h.rooms[note.ID]; exists {
		return room
	}

	room := newRoom(note, h.session, h.cfg, func(r *Room) {
		h.mu.Lock()
		// Jangan hapus jika room sudah digantikan instance baru, masih ada klien, atau masih menunggu retry flush.
		if current, ok := h.rooms[r.noteID]; ok && current == r && r.CanEvict() {
			delete(h.rooms, r.noteID)
		}
		h.mu.Unlock()
	})
	h.rooms[note.ID] = room
	return room
}

// RoomCount mengembalikan jumlah room aktif (untuk test & observability).
func (h *Hub) RoomCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.rooms)
}

// HasRoom memeriksa apakah room untuk noteID masih ada di Hub.
func (h *Hub) HasRoom(noteID string) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	_, ok := h.rooms[noteID]
	return ok
}

// OnExternalSave menyinkronkan pembaruan HTTP PUT ke room WS yang sedang aktif.
func (h *Hub) OnExternalSave(noteID, title, content string, version uint) {
	h.mu.RLock()
	room, ok := h.rooms[noteID]
	h.mu.RUnlock()
	if ok {
		room.ApplyExternalSave(title, content, version)
	}
}

// OnSettingsChanged menindaklanjuti perubahan password atau kedaluwarsa pada room aktif.
func (h *Hub) OnSettingsChanged(noteID string, passwordChanged bool, expiresAt *time.Time) {
	h.mu.RLock()
	room, ok := h.rooms[noteID]
	h.mu.RUnlock()
	if !ok {
		return
	}
	room.SetExpiresAt(expiresAt)
	if passwordChanged {
		room.DisconnectAll(websocket.ClosePolicyViolation, "password changed")
	}
}

// Shutdown menghentikan seluruh timer debounce/retry, mem-flush semua room kotor ke database,
// dan menutup koneksi WebSocket aktif dengan close code 1001 (Going Away).
func (h *Hub) Shutdown(ctx context.Context) error {
	h.mu.Lock()
	rooms := make([]*Room, 0, len(h.rooms))
	for _, r := range h.rooms {
		rooms = append(rooms, r)
	}
	h.mu.Unlock()

	var firstErr error
	for _, r := range rooms {
		r.StopTimers()
		if err := r.FlushToDBWithContext(ctx); err != nil && firstErr == nil {
			firstErr = err
		}
		r.DisconnectAll(websocket.CloseGoingAway, "server shutting down")
	}
	return firstErr
}
