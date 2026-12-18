package mysql

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"notely/internal/domain"

	"github.com/jmoiron/sqlx"
)

type noteMySQLRepo struct {
	db *sqlx.DB
}

func NewNoteMySQLRepository(db *sqlx.DB) domain.NoteRepository {
	return &noteMySQLRepo{db: db}
}

func (r *noteMySQLRepo) Create(ctx context.Context, n *domain.Note) error {
	query := `
		INSERT INTO notes (id, edit_slug, view_slug, title, content, version, password_hash, expires_at, last_edited_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.ExecContext(ctx, query,
		n.ID, n.EditSlug, n.ViewSlug, n.Title, n.Content,
		n.Version, n.PasswordHash, n.ExpiresAt, n.LastEditedAt,
	)
	return err
}

func (r *noteMySQLRepo) FindByID(ctx context.Context, id string) (*domain.Note, error) {
	var n domain.Note
	query := `
		SELECT id, edit_slug, view_slug, title, content, version, password_hash, expires_at, last_edited_at, created_at, updated_at
		FROM notes
		WHERE id = ?
		LIMIT 1
	`
	if err := r.db.GetContext(ctx, &n, query, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNoteNotFound
		}
		return nil, err
	}
	n.IsProtected = n.PasswordHash != nil && *n.PasswordHash != ""
	n.AccessMode = domain.AccessModeEdit
	return &n, nil
}

func (r *noteMySQLRepo) FindBySlug(ctx context.Context, slug string) (*domain.Note, error) {
	var n domain.Note
	query := `
		SELECT id, edit_slug, view_slug, title, content, version, password_hash, expires_at, last_edited_at, created_at, updated_at
		FROM notes
		WHERE edit_slug = ? OR view_slug = ?
		LIMIT 1
	`
	if err := r.db.GetContext(ctx, &n, query, slug, slug); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNoteNotFound
		}
		return nil, err
	}

	n.IsProtected = n.PasswordHash != nil && *n.PasswordHash != ""
	if n.EditSlug == slug {
		n.AccessMode = domain.AccessModeEdit
	} else {
		n.AccessMode = domain.AccessModeView
		n.EditSlug = "" // Jangan bocorkan edit_slug ke pengguna view-only
	}

	return &n, nil
}

func (r *noteMySQLRepo) UpdateContent(ctx context.Context, id, title, content string, expectedVersion uint) (uint, error) {
	query := `
		UPDATE notes
		SET title = ?, content = ?, version = version + 1, last_edited_at = NOW()
		WHERE id = ? AND version = ?
	`
	res, err := r.db.ExecContext(ctx, query, title, content, id, expectedVersion)
	if err != nil {
		return 0, err
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return 0, err
	}
	if affected == 0 {
		return 0, domain.ErrVersionConflict
	}

	return expectedVersion + 1, nil
}

func (r *noteMySQLRepo) UpdateSettings(ctx context.Context, id string, passwordHash *string, expiresAt *time.Time) error {
	query := `UPDATE notes SET password_hash = ?, expires_at = ? WHERE id = ?`
	_, err := r.db.ExecContext(ctx, query, passwordHash, expiresAt, id)
	return err
}

func (r *noteMySQLRepo) DeleteExpired(ctx context.Context) (int64, error) {
	query := `DELETE FROM notes WHERE expires_at IS NOT NULL AND expires_at < NOW()`
	res, err := r.db.ExecContext(ctx, query)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
