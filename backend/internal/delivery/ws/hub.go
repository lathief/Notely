package ws

import (
	"sync"

	"notely/internal/domain"
	"notely/internal/usecase"
)

// Hub mengelola seluruh Room aktif secara thread-safe
type Hub struct {
	rooms   map[string]*Room
	mu      sync.RWMutex
	usecase *usecase.NoteUsecase
}

func NewHub(uc *usecase.NoteUsecase) *Hub {
	return &Hub{
		rooms:   make(map[string]*Room),
		usecase: uc,
	}
}

func (h *Hub) GetOrCreateRoom(note *domain.Note) *Room {
	h.mu.Lock()
	defer h.mu.Unlock()

	if room, exists := h.rooms[note.ID]; exists {
		return room
	}

	room := newRoom(note, h.usecase, func(r *Room) {
		h.mu.Lock()
		// Jangan hapus jika room sudah digantikan instance baru
		if current, ok := h.rooms[r.noteID]; ok && current == r && r.IsEmpty() {
			delete(h.rooms, r.noteID)
		}
		h.mu.Unlock()
	})
	h.rooms[note.ID] = room
	return room
}
