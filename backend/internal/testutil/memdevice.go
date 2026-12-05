package testutil

import (
	"context"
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

// Get dipakai test untuk memeriksa isi relasi.
func (r *MemDeviceRepo) Get(deviceID, noteID string) (DeviceEntry, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	e, ok := r.Entries[key(deviceID, noteID)]
	return e, ok
}
