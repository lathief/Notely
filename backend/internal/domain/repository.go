package domain

import (
	"context"
	"time"
)

type NoteRepository interface {
	Create(ctx context.Context, note *Note) error
	FindByID(ctx context.Context, id string) (*Note, error)
	FindBySlug(ctx context.Context, slug string) (*Note, error)
	UpdateContent(ctx context.Context, id, title, content string, expectedVersion uint) (uint, error)
	UpdateSettings(ctx context.Context, id string, passwordHash *string, expiresAt *time.Time) error
	DeleteExpired(ctx context.Context) (int64, error)
}
