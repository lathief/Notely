package ws

import (
	"context"
	"encoding/json"
	"errors"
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
	closeOnce  sync.Once
}

func (c *Client) closeSend() {
	c.closeOnce.Do(func() {
		close(c.Send)
	})
}

// Room menyimpan state satu catatan di memori dan menyinkronkannya ke MySQL melalui NoteSessionService.
type Room struct {
	noteID      string
	title       string
	content     string
	version     uint
	expiresAt   *time.Time
	clients     map[*Client]bool
	isDirty     bool
	dirtyGen    uint64
	retryCount  int
	retryActive bool
	flushTimer  *time.Timer
	retryTimer  *time.Timer
	expiryTimer *time.Timer
	mu          sync.Mutex
	flushMu     sync.Mutex // menserialisasi FlushToDB agar tidak balapan antar-timer dan Unregister
	session     *usecase.NoteSessionService
	cfg         HubConfig
	onEmptyRoom func(room *Room)
}

func newRoom(note *domain.Note, session *usecase.NoteSessionService, cfg HubConfig, onEmpty func(*Room)) *Room {
	var exp *time.Time
	if note.ExpiresAt != nil {
		t := *note.ExpiresAt
		exp = &t
	}
	r := &Room{
		noteID:      note.ID,
		title:       note.Title,
		content:     note.Content,
		version:     note.Version,
		expiresAt:   exp,
		clients:     make(map[*Client]bool),
		session:     session,
		cfg:         cfg,
		onEmptyRoom: onEmpty,
	}
	r.resetExpiryTimerLocked()
	return r
}

func (r *Room) Register(c *Client) {
	_ = r.TryRegister(c, 0)
}

// TryRegister mendaftarkan klien secara atomik dengan batas maksimum koneksi per room (maxClients <= 0 berarti tanpa batas).
func (r *Room) TryRegister(c *Client, maxClients int) bool {
	r.mu.Lock()
	if maxClients > 0 && len(r.clients) >= maxClients {
		r.mu.Unlock()
		return false
	}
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
	r.mu.Unlock()

	if data, err := json.Marshal(initMsg); err == nil {
		r.mu.Lock()
		if r.clients[c] {
			select {
			case c.Send <- data:
			default:
			}
		}
		r.mu.Unlock()
	}

	r.broadcastPresence()
	return true
}

func (r *Room) Unregister(c *Client) {
	r.mu.Lock()
	if _, ok := r.clients[c]; ok {
		delete(r.clients, c)
		c.closeSend()
	}
	remaining := len(r.clients)
	if remaining == 0 {
		if r.flushTimer != nil {
			r.flushTimer.Stop()
			r.flushTimer = nil
		}
		if r.expiryTimer != nil {
			r.expiryTimer.Stop()
			r.expiryTimer = nil
		}
	}
	r.mu.Unlock()

	if remaining == 0 {
		// Flush terakhir sebelum room boleh dihapus dari RAM.
		// Bila gagal karena gangguan DB sementara, tahan room dan jadwalkan retry dengan exponential backoff.
		if err := r.FlushToDB(); err != nil && !isTerminalFlushErr(err) {
			if r.scheduleRetryFlush() {
				return
			}
		}
		if r.onEmptyRoom != nil && r.CanEvict() {
			r.onEmptyRoom(r)
		}
		return
	}
	r.broadcastPresence()
}

func isTerminalFlushErr(err error) bool {
	return errors.Is(err, domain.ErrNoteNotFound) || errors.Is(err, domain.ErrNoteExpired)
}

func (r *Room) scheduleRetryFlush() bool {
	r.mu.Lock()
	if !r.isDirty {
		r.retryActive = false
		r.mu.Unlock()
		return false
	}
	if r.retryCount >= r.cfg.MaxFlushRetries {
		slog.Error("batas retry flush tercapai, menghentikan penahanan room", "note_id", r.noteID, "retries", r.retryCount)
		r.retryActive = false
		r.mu.Unlock()
		return false
	}
	shift := r.retryCount - 1
	if shift < 0 {
		shift = 0
	}
	delay := r.cfg.RetryBaseDelay << shift
	r.retryActive = true
	if r.retryTimer != nil {
		r.retryTimer.Stop()
	}
	r.retryTimer = time.AfterFunc(delay, r.runRetryFlush)
	r.mu.Unlock()
	return true
}

func (r *Room) runRetryFlush() {
	err := r.FlushToDB()
	if err != nil && !isTerminalFlushErr(err) {
		if r.scheduleRetryFlush() {
			return
		}
	}
	r.mu.Lock()
	r.retryActive = false
	r.retryTimer = nil
	canEvict := len(r.clients) == 0 && !r.isDirty
	exhausted := len(r.clients) == 0 && r.retryCount >= r.cfg.MaxFlushRetries
	r.mu.Unlock()

	if (canEvict || exhausted || isTerminalFlushErr(err)) && r.onEmptyRoom != nil && r.CanEvict() {
		r.onEmptyRoom(r)
	}
}

func (r *Room) IsEmpty() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.clients) == 0
}

// CanEvict bernilai true hanya bila tidak ada klien aktif dan tidak ada retry flush tertunda.
func (r *Room) CanEvict() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.clients) == 0 && !r.retryActive
}

func (r *Room) IsDirty() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.isDirty
}

func (r *Room) HandleUpdate(sender *Client, title, content, senderID string) {
	if sender.AccessMode != domain.AccessModeEdit {
		return
	}

	r.mu.Lock()
	r.title = title
	r.content = content
	r.isDirty = true
	r.dirtyGen++

	// Reset debounce timer (simpan ke MySQL setelah ketikan terakhir)
	if r.flushTimer != nil {
		r.flushTimer.Stop()
	}
	r.flushTimer = time.AfterFunc(r.cfg.DebounceDelay, func() {
		_ = r.FlushToDB()
	})

	broadcastMsg := WSMessage{
		Type: "CONTENT_BROADCAST",
		Payload: map[string]any{
			"title":     r.title,
			"content":   r.content,
			"sender_id": senderID,
		},
		Timestamp: time.Now().UTC(),
	}
	r.mu.Unlock()

	// Marshal di luar mutex agar payload besar tidak menahan lock room
	data, err := json.Marshal(broadcastMsg)
	if err != nil {
		return
	}
	r.fanOut(data, sender)
}

// ApplyExternalSave menyinkronkan penyimpanan dari HTTP PUT ke state in-memory room dan klien WS aktif.
func (r *Room) ApplyExternalSave(title, content string, version uint) {
	r.mu.Lock()
	r.title = title
	r.content = content
	r.version = version
	r.isDirty = false
	r.dirtyGen++
	r.retryCount = 0
	if r.flushTimer != nil {
		r.flushTimer.Stop()
		r.flushTimer = nil
	}
	broadcastMsg := WSMessage{
		Type: "CONTENT_BROADCAST",
		Payload: map[string]any{
			"title":     r.title,
			"content":   r.content,
			"sender_id": "http-api",
		},
		Timestamp: time.Now().UTC(),
	}
	savedMsg := WSMessage{
		Type: "SYNC_SAVED",
		Payload: map[string]any{
			"version": version,
			"status":  "SAVED",
		},
		Timestamp: time.Now().UTC(),
	}
	r.mu.Unlock()

	if data, err := json.Marshal(broadcastMsg); err == nil {
		r.fanOut(data, nil)
	}
	if data, err := json.Marshal(savedMsg); err == nil {
		r.fanOut(data, nil)
	}
}

func (r *Room) SetExpiresAt(expiresAt *time.Time) {
	r.mu.Lock()
	if expiresAt == nil {
		r.expiresAt = nil
	} else {
		t := *expiresAt
		r.expiresAt = &t
	}
	r.resetExpiryTimerLocked()
	r.mu.Unlock()
}

func (r *Room) resetExpiryTimerLocked() {
	if r.expiryTimer != nil {
		r.expiryTimer.Stop()
		r.expiryTimer = nil
	}
	if r.expiresAt == nil {
		return
	}
	wait := time.Until(*r.expiresAt)
	if wait < 0 {
		wait = 0
	}
	r.expiryTimer = time.AfterFunc(wait, r.handleExpired)
}

func (r *Room) handleExpired() {
	r.mu.Lock()
	if r.expiresAt == nil || !time.Now().After(*r.expiresAt) {
		r.mu.Unlock()
		return
	}
	r.isDirty = false
	r.retryActive = false
	if r.flushTimer != nil {
		r.flushTimer.Stop()
		r.flushTimer = nil
	}
	if r.retryTimer != nil {
		r.retryTimer.Stop()
		r.retryTimer = nil
	}
	r.expiryTimer = nil
	r.mu.Unlock()

	r.DisconnectAll(websocket.CloseGoingAway, "note expired")
	if r.onEmptyRoom != nil && r.CanEvict() {
		r.onEmptyRoom(r)
	}
}

func (r *Room) IsExpired() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.expiresAt != nil && time.Now().After(*r.expiresAt)
}

// DisconnectAll mengirim close frame dan menutup koneksi seluruh klien aktif di room ini.
func (r *Room) DisconnectAll(closeCode int, reason string) {
	r.mu.Lock()
	clients := make([]*Client, 0, len(r.clients))
	for c := range r.clients {
		clients = append(clients, c)
	}
	r.mu.Unlock()

	msg := websocket.FormatCloseMessage(closeCode, reason)
	for _, c := range clients {
		if c.Conn != nil {
			_ = c.Conn.WriteControl(websocket.CloseMessage, msg, time.Now().Add(time.Second))
			_ = c.Conn.Close()
		}
	}
}

// StopTimers menghentikan timer debounce dan retry flush yang tertunda (dipakai saat shutdown).
func (r *Room) StopTimers() {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.flushTimer != nil {
		r.flushTimer.Stop()
		r.flushTimer = nil
	}
	if r.retryTimer != nil {
		r.retryTimer.Stop()
		r.retryTimer = nil
	}
	if r.expiryTimer != nil {
		r.expiryTimer.Stop()
		r.expiryTimer = nil
	}
	r.retryActive = false
}

func (r *Room) FlushToDB() error {
	ctx, cancel := context.WithTimeout(context.Background(), r.cfg.FlushTimeout)
	defer cancel()
	return r.FlushToDBWithContext(ctx)
}

func (r *Room) FlushToDBWithContext(ctx context.Context) error {
	r.flushMu.Lock()
	defer r.flushMu.Unlock()

	r.mu.Lock()
	if !r.isDirty {
		r.mu.Unlock()
		return nil
	}
	title := r.title
	content := r.content
	ver := r.version
	snapGen := r.dirtyGen
	r.mu.Unlock()

	newVer, err := r.session.SaveWithRebase(ctx, r.noteID, title, content, ver)
	if err != nil {
		slog.Error("gagal flush ke MySQL", "note_id", r.noteID, "err", err)
		r.mu.Lock()
		if isTerminalFlushErr(err) {
			r.isDirty = false
			r.retryActive = false
		} else {
			r.isDirty = true
			r.retryCount++
		}
		r.mu.Unlock()
		if isTerminalFlushErr(err) {
			r.DisconnectAll(websocket.CloseGoingAway, "note expired or deleted")
		}
		return err
	}

	r.mu.Lock()
	r.version = newVer
	r.retryCount = 0
	if r.dirtyGen == snapGen {
		r.isDirty = false
	} else {
		// Ada ketikan baru selama flush berjalan: jadwalkan flush berikutnya.
		if r.flushTimer != nil {
			r.flushTimer.Stop()
		}
		r.flushTimer = time.AfterFunc(r.cfg.DebounceDelay, func() {
			_ = r.FlushToDB()
		})
	}
	r.mu.Unlock()

	savedMsg := WSMessage{
		Type: "SYNC_SAVED",
		Payload: map[string]any{
			"version": newVer,
			"status":  "SAVED",
		},
		Timestamp: time.Now().UTC(),
	}
	if data, err := json.Marshal(savedMsg); err == nil {
		r.fanOut(data, nil)
	}
	return nil
}

func (r *Room) fanOut(data []byte, exclude *Client) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for client := range r.clients {
		if client == exclude {
			continue
		}
		select {
		case client.Send <- data:
		default:
		}
	}
}

func (r *Room) broadcastPresence() {
	r.mu.Lock()
	activeCount := len(r.clients)
	r.mu.Unlock()

	msg := WSMessage{
		Type: "PRESENCE_UPDATE",
		Payload: map[string]any{
			"active_users": activeCount,
		},
		Timestamp: time.Now().UTC(),
	}
	if data, err := json.Marshal(msg); err == nil {
		r.fanOut(data, nil)
	}
}
