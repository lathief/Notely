package domain

import (
	"errors"
	"time"
)

type AccessMode string

const (
	AccessModeEdit AccessMode = "EDIT"
	AccessModeView AccessMode = "VIEW"
)

var (
	ErrNoteNotFound    = errors.New("note not found")
	ErrNoteExpired     = errors.New("note has expired")
	ErrInvalidPassword = errors.New("invalid note password")
	ErrUnauthorized    = errors.New("read-only access cannot modify note")
	ErrVersionConflict = errors.New("optimistic lock version conflict")
)

type Note struct {
	ID           string     `db:"id" json:"id"`
	EditSlug     string     `db:"edit_slug" json:"edit_slug,omitempty"`
	ViewSlug     string     `db:"view_slug" json:"view_slug"`
	Title        string     `db:"title" json:"title"`
	Content      string     `db:"content" json:"content"`
	Version      uint       `db:"version" json:"version"`
	PasswordHash *string    `db:"password_hash" json:"-"`
	ExpiresAt    *time.Time `db:"expires_at" json:"expires_at"`
	LastEditedAt time.Time  `db:"last_edited_at" json:"last_edited_at"`
	CreatedAt    time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt    time.Time  `db:"updated_at" json:"updated_at"`

	// Computed fields (tidak disimpan di kolom DB)
	AccessMode  AccessMode `db:"-" json:"access_mode"`
	IsProtected bool       `db:"-" json:"is_protected"`
}

func (n *Note) IsExpired() bool {
	return n.ExpiresAt != nil && time.Now().After(*n.ExpiresAt)
}
