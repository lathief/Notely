// Package testutil berisi fake yang dipakai bersama oleh test lintas paket.
package testutil

import (
	"context"
	"sync"
	"time"

	"notely/internal/domain"
)

// MemRepo adalah NoteRepository di memori dengan semantik yang sama seperti implementasi MySQL.
type MemRepo struct {
	mu    sync.Mutex
	Notes map[string]*domain.Note // key: id
}

func NewMemRepo() *MemRepo { return &MemRepo{Notes: map[string]*domain.Note{}} }

func (r *MemRepo) Create(_ context.Context, n *domain.Note) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	c := *n
	r.Notes[n.ID] = &c
	return nil
}

// ByID mengembalikan salinan catatan, atau nil bila tidak ada.
func (r *MemRepo) ByID(id string) *domain.Note {
	r.mu.Lock()
	defer r.mu.Unlock()
	if n, ok := r.Notes[id]; ok {
		c := *n
		return &c
	}
	return nil
}

func (r *MemRepo) FindByID(_ context.Context, id string) (*domain.Note, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	n, ok := r.Notes[id]
	if !ok {
		return nil, domain.ErrNoteNotFound
	}
	c := *n
	c.IsProtected = c.PasswordHash != nil && *c.PasswordHash != ""
	c.AccessMode = domain.AccessModeEdit
	return &c, nil
}

func (r *MemRepo) FindBySlug(_ context.Context, slug string) (*domain.Note, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, n := range r.Notes {
		if n.EditSlug != slug && n.ViewSlug != slug {
			continue
		}
		c := *n
		c.IsProtected = c.PasswordHash != nil && *c.PasswordHash != ""
		if c.EditSlug == slug {
			c.AccessMode = domain.AccessModeEdit
		} else {
			c.AccessMode = domain.AccessModeView
			c.EditSlug = ""
		}
		return &c, nil
	}
	return nil, domain.ErrNoteNotFound
}

func (r *MemRepo) UpdateContent(_ context.Context, id, title, content string, expectedVersion uint) (uint, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	n, ok := r.Notes[id]
	if !ok || n.Version != expectedVersion {
		return 0, domain.ErrVersionConflict
	}
	n.Title, n.Content = title, content
	n.Version++
	return n.Version, nil
}

func (r *MemRepo) UpdateSettings(_ context.Context, id string, passwordHash *string, expiresAt *time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if n, ok := r.Notes[id]; ok {
		n.PasswordHash, n.ExpiresAt = passwordHash, expiresAt
	}
	return nil
}

func (r *MemRepo) DeleteExpired(_ context.Context) (int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var deleted int64
	for id, n := range r.Notes {
		if n.IsExpired() {
			delete(r.Notes, id)
			deleted++
		}
	}
	return deleted, nil
}
