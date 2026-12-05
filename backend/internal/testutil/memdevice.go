package testutil

import (
	"context"
	"sort"
	"strings"
	"sync"
	"time"

	"notely/internal/domain"
)

type DeviceEntry struct {
	Role         domain.AccessMode
	LastOpenedAt time.Time
}

// MemDeviceRepo adalah DeviceNoteRepository di memori dengan semantik yang sama seperti implementasi MySQL.
type MemDeviceRepo struct {
	mu      sync.Mutex
	Entries map[string]DeviceEntry // key: deviceID + "|" + noteID
	Notes   *MemRepo
}

func NewMemDeviceRepo(notes *MemRepo) *MemDeviceRepo {
	return &MemDeviceRepo{Entries: map[string]DeviceEntry{}, Notes: notes}
}

func key(deviceID, noteID string) string { return deviceID + "|" + noteID }

func (r *MemDeviceRepo) Touch(_ context.Context, deviceID, noteID string, role domain.AccessMode) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	e := r.Entries[key(deviceID, noteID)]
	if e.Role != domain.AccessModeEdit {
		e.Role = role
	}
	e.LastOpenedAt = time.Now()
	r.Entries[key(deviceID, noteID)] = e
	return nil
}

func (r *MemDeviceRepo) List(_ context.Context, deviceID string, f domain.ListFilter) ([]domain.DeviceNoteItem, int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var all []domain.DeviceNoteItem
	for k, e := range r.Entries {
		dev, noteID, _ := strings.Cut(k, "|")
		if dev != deviceID {
			continue
		}
		n := r.Notes.ByID(noteID)
		if n == nil || n.IsExpired() {
			continue
		}
		slug := n.ViewSlug
		if e.Role == domain.AccessModeEdit {
			slug = n.EditSlug
		}
		all = append(all, domain.DeviceNoteItem{
			NoteID: n.ID, Slug: slug, Role: e.Role, Title: n.Title,
			IsProtected: n.PasswordHash != nil && *n.PasswordHash != "",
			ExpiresAt:   n.ExpiresAt, LastEditedAt: n.LastEditedAt, LastOpenedAt: e.LastOpenedAt,
		})
	}
	sort.Slice(all, func(i, j int) bool {
		if !all[i].LastOpenedAt.Equal(all[j].LastOpenedAt) {
			return all[i].LastOpenedAt.After(all[j].LastOpenedAt)
		}
		return all[i].NoteID < all[j].NoteID
	})
	total := len(all)
	lo := min(f.Offset, total)
	hi := min(lo+f.Limit, total)
	return append([]domain.DeviceNoteItem{}, all[lo:hi]...), total, nil
}

func (r *MemDeviceRepo) Remove(_ context.Context, deviceID, noteID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.Entries[key(deviceID, noteID)]; !ok {
		return domain.ErrNotInList
	}
	delete(r.Entries, key(deviceID, noteID))
	return nil
}

// Get dipakai test untuk memeriksa isi relasi.
func (r *MemDeviceRepo) Get(deviceID, noteID string) (DeviceEntry, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	e, ok := r.Entries[key(deviceID, noteID)]
	return e, ok
}
