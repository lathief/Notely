package ws

import (
	"context"
	"encoding/json"
	"log/slog"
	"sync"
	"time"

	"notely/internal/domain"
	"notely/internal/usecase"

	"github.com/gofiber/contrib/websocket"
)

type WSMessage struct {
	Type      string         `json:"type"`
	Payload   map[string]any `json:"payload"`
	Timestamp time.Time      `json:"timestamp"`
}

type Client struct {
	Conn       *websocket.Conn
	AccessMode domain.AccessMode
	Send       chan []byte
}

// Room menyimpan state satu catatan di memori dan menyinkronkannya ke MySQL
type Room struct {
	noteID      string
	title       string
	content     string
	version     uint
	clients     map[*Client]bool
	isDirty     bool
	flushTimer  *time.Timer
	mu          sync.Mutex
	usecase     *usecase.NoteUsecase
	onEmptyRoom func(room *Room)
}

func newRoom(note *domain.Note, uc *usecase.NoteUsecase, onEmpty func(*Room)) *Room {
	return &Room{
		noteID:      note.ID,
		title:       note.Title,
		content:     note.Content,
		version:     note.Version,
		clients:     make(map[*Client]bool),
		usecase:     uc,
		onEmptyRoom: onEmpty,
	}
}

func (r *Room) Register(c *Client) {
	r.mu.Lock()
	r.clients[c] = true
	activeCount := len(r.clients)
	initMsg := WSMessage{
		Type: "INIT_STATE",
		Payload: map[string]any{
			"title":        r.title,
			"content":      r.content,
			"version":      r.version,
			"access_mode":  c.AccessMode,
			"active_users": activeCount,
		},
		Timestamp: time.Now().UTC(),
	}
	if data, err := json.Marshal(initMsg); err == nil {
		select {
		case c.Send <- data:
		default:
		}
	}
	r.mu.Unlock()

	r.broadcastPresence()
}

func (r *Room) Unregister(c *Client) {
	r.mu.Lock()
	if _, ok := r.clients[c]; ok {
		delete(r.clients, c)
		close(c.Send)
	}
	remaining := len(r.clients)
	if remaining == 0 && r.flushTimer != nil {
		r.flushTimer.Stop()
		r.flushTimer = nil
	}
	r.mu.Unlock()

	if remaining == 0 {
		// Flush terakhir sebelum room dihapus dari RAM
		r.FlushToDB()
		if r.onEmptyRoom != nil {
			r.onEmptyRoom(r)
		}
		return
	}
	r.broadcastPresence()
}

func (r *Room) IsEmpty() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.clients) == 0
}

func (r *Room) HandleUpdate(sender *Client, title, content, senderID string) {
	if sender.AccessMode != domain.AccessModeEdit {
		return
	}

	r.mu.Lock()
	r.title = title
	r.content = content
	r.isDirty = true

	// Reset debounce timer (simpan ke MySQL 2 detik setelah ketikan terakhir)
	if r.flushTimer != nil {
		r.flushTimer.Stop()
	}
	r.flushTimer = time.AfterFunc(2*time.Second, r.FlushToDB)

	broadcastMsg := WSMessage{
		Type: "CONTENT_BROADCAST",
		Payload: map[string]any{
			"title":     r.title,
			"content":   r.content,
			"sender_id": senderID,
		},
		Timestamp: time.Now().UTC(),
	}
	data, _ := json.Marshal(broadcastMsg)

	for client := range r.clients {
		if client == sender {
			continue
		}
		select {
		case client.Send <- data:
		default:
		}
	}
	r.mu.Unlock()
}

func (r *Room) FlushToDB() {
	r.mu.Lock()
	if !r.isDirty {
		r.mu.Unlock()
		return
	}
	title := r.title
	content := r.content
	ver := r.version
	r.isDirty = false
	r.mu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	newVer, err := r.usecase.SaveContent(ctx, r.noteID, title, content, ver)
	if err != nil {
		slog.Error("gagal flush ke MySQL", "note_id", r.noteID, "err", err)
		r.mu.Lock()
		r.isDirty = true
		r.mu.Unlock()
		return
	}

	r.mu.Lock()
	r.version = newVer
	savedMsg := WSMessage{
		Type: "SYNC_SAVED",
		Payload: map[string]any{
			"version": newVer,
			"status":  "SAVED",
		},
		Timestamp: time.Now().UTC(),
	}
	data, _ := json.Marshal(savedMsg)
	for client := range r.clients {
		select {
		case client.Send <- data:
		default:
		}
	}
	r.mu.Unlock()
}

func (r *Room) broadcastPresence() {
	r.mu.Lock()
	defer r.mu.Unlock()

	msg := WSMessage{
		Type: "PRESENCE_UPDATE",
		Payload: map[string]any{
			"active_users": len(r.clients),
		},
		Timestamp: time.Now().UTC(),
	}
	data, _ := json.Marshal(msg)
	for client := range r.clients {
		select {
		case client.Send <- data:
		default:
		}
	}
}
