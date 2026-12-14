package domain

import (
	"errors"
	"time"
	"unicode/utf8"
)

type AccessMode string

const (
	AccessModeEdit AccessMode = "EDIT"
	AccessModeView AccessMode = "VIEW"
)

var (
	ErrNoteNotFound          = errors.New("note not found")
	ErrNoteExpired           = errors.New("note has expired")
	ErrInvalidPassword       = errors.New("invalid note password")
	ErrInvalidPasswordLength = errors.New("password length must be between 8 and 72 bytes")
	ErrInvalidTTL            = errors.New("ttl_hours must be 0 or between 1 and 8760")
	ErrUnauthorized          = errors.New("read-only access cannot modify note")
	ErrVersionConflict       = errors.New("optimistic lock version conflict")
	ErrTitleTooLong          = errors.New("note title too long")
	ErrContentTooLarge       = errors.New("note content too large")
)

const (
	MaxTitleRunes    = 255     // sesuai kolom notes.title VARCHAR(255)
	MaxContentBytes  = 1 << 20 // 1 MiB
	MinPasswordBytes = 8
	MaxPasswordBytes = 72   // batas maksimum bcrypt
	MaxTTLHours      = 8760 // 1 tahun; mencegah overflow time.Duration & batas TIMESTAMP 2038
)

// ValidateNoteInput memeriksa batas ukuran judul dan isi sebelum diterima ke RAM atau DB.
func ValidateNoteInput(title, content string) error {
	if utf8.RuneCountInString(title) > MaxTitleRunes {
		return ErrTitleTooLong
	}
	if len(content) > MaxContentBytes {
		return ErrContentTooLarge
	}
	return nil
}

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
