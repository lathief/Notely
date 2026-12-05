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
