package mysql

import (
	"context"

	"notely/internal/domain"

	"github.com/jmoiron/sqlx"
)

type deviceMySQLRepo struct {
	db *sqlx.DB
}

func NewDeviceNoteMySQLRepository(db *sqlx.DB) domain.DeviceNoteRepository {
	return &deviceMySQLRepo{db: db}
}

const listFrom = `
	FROM device_notes d
	JOIN notes n ON n.id = d.note_id
	WHERE d.device_id = ? AND (n.expires_at IS NULL OR n.expires_at > NOW())`

func (r *deviceMySQLRepo) List(ctx context.Context, deviceID string, f domain.ListFilter) ([]domain.DeviceNoteItem, int, error) {
	var total int
	if err := r.db.GetContext(ctx, &total, "SELECT COUNT(*) "+listFrom, deviceID); err != nil {
		return nil, 0, err
	}
	items := []domain.DeviceNoteItem{}
	err := r.db.SelectContext(ctx, &items, `
		SELECT n.id AS note_id,
		       IF(d.role = 'EDIT', n.edit_slug, n.view_slug) AS slug,
		       d.role AS role,
		       n.title AS title,
		       (n.password_hash IS NOT NULL AND n.password_hash <> '') AS is_protected,
		       n.expires_at AS expires_at,
		       n.last_edited_at AS last_edited_at,
		       d.last_opened_at AS last_opened_at`+listFrom+`
		ORDER BY d.last_opened_at DESC, n.id
		LIMIT ? OFFSET ?`, deviceID, f.Limit, f.Offset)
	return items, total, err
}

func (r *deviceMySQLRepo) Remove(ctx context.Context, deviceID, noteID string) error {
	res, err := r.db.ExecContext(ctx, "DELETE FROM device_notes WHERE device_id = ? AND note_id = ?", deviceID, noteID)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil {
		return err
	} else if n == 0 {
		return domain.ErrNotInList
	}
	return nil
}

func (r *deviceMySQLRepo) Touch(ctx context.Context, deviceID, noteID string, role domain.AccessMode) error {
	// Alias baris (AS new) menggantikan VALUES() yang sudah deprecated sejak MySQL 8.0.20
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO device_notes (device_id, note_id, role)
		VALUES (?, ?, ?) AS new
		ON DUPLICATE KEY UPDATE
			role = IF(new.role = 'EDIT', 'EDIT', device_notes.role),
			last_opened_at = CURRENT_TIMESTAMP
	`, deviceID, noteID, string(role))
	return err
}
