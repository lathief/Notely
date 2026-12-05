package mysql

import (
	"context"
	"errors"

	"notely/internal/domain"

	driver "github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"
)

// errnoFKViolation: baris induk tidak ada (device_notes untuk tag).
const errnoFKViolation = 1452

type deviceMySQLRepo struct {
	db *sqlx.DB
}

func NewDeviceNoteMySQLRepository(db *sqlx.DB) domain.DeviceNoteRepository {
	return &deviceMySQLRepo{db: db}
}

// listFrom menyusun klausa FROM/WHERE bersama untuk COUNT dan SELECT daftar catatan.
func listFrom(deviceID string, f domain.ListFilter) (string, []any) {
	q := `
	FROM device_notes d
	JOIN notes n ON n.id = d.note_id
	WHERE d.device_id = ? AND (n.expires_at IS NULL OR n.expires_at > NOW())`
	args := []any{deviceID}
	if f.Tag != "" {
		q += ` AND EXISTS (SELECT 1 FROM device_note_tags t
		                   WHERE t.device_id = d.device_id AND t.note_id = d.note_id AND t.tag = ?)`
		args = append(args, f.Tag)
	}
	return q, args
}

func (r *deviceMySQLRepo) List(ctx context.Context, deviceID string, f domain.ListFilter) ([]domain.DeviceNoteItem, int, error) {
	from, args := listFrom(deviceID, f)

	var total int
	if err := r.db.GetContext(ctx, &total, "SELECT COUNT(*) "+from, args...); err != nil {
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
		       d.last_opened_at AS last_opened_at`+from+`
		ORDER BY d.last_opened_at DESC, n.id
		LIMIT ? OFFSET ?`, append(args, f.Limit, f.Offset)...)
	if err != nil {
		return nil, 0, err
	}
	return items, total, r.attachTags(ctx, deviceID, items)
}

// attachTags mengisi Tags semua item dengan satu query tambahan. Tags selalu non-nil agar JSON berupa [] bukan null.
func (r *deviceMySQLRepo) attachTags(ctx context.Context, deviceID string, items []domain.DeviceNoteItem) error {
	for i := range items {
		items[i].Tags = []string{}
	}
	if len(items) == 0 {
		return nil
	}
	ids := make([]string, len(items))
	pos := make(map[string]int, len(items))
	for i, it := range items {
		ids[i] = it.NoteID
		pos[it.NoteID] = i
	}
	query, args, err := sqlx.In("SELECT note_id, tag FROM device_note_tags WHERE device_id = ? AND note_id IN (?) ORDER BY tag", deviceID, ids)
	if err != nil {
		return err
	}
	var rows []struct {
		NoteID string `db:"note_id"`
		Tag    string `db:"tag"`
	}
	if err := r.db.SelectContext(ctx, &rows, query, args...); err != nil {
		return err
	}
	for _, row := range rows {
		items[pos[row.NoteID]].Tags = append(items[pos[row.NoteID]].Tags, row.Tag)
	}
	return nil
}

func (r *deviceMySQLRepo) Remove(ctx context.Context, deviceID, noteID string) error {
	// Tag ikut terhapus lewat ON DELETE CASCADE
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

func (r *deviceMySQLRepo) NoteTags(ctx context.Context, deviceID, noteID string) ([]string, error) {
	tags := []string{}
	err := r.db.SelectContext(ctx, &tags, "SELECT tag FROM device_note_tags WHERE device_id = ? AND note_id = ? ORDER BY tag", deviceID, noteID)
	return tags, err
}

func (r *deviceMySQLRepo) AddTag(ctx context.Context, deviceID, noteID, tag string) error {
	// Bukan INSERT IGNORE: IGNORE mengubah pelanggaran foreign key menjadi warning, padahal itu sinyal "tidak ada di daftar".
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO device_note_tags (device_id, note_id, tag) VALUES (?, ?, ?)
		ON DUPLICATE KEY UPDATE tag = device_note_tags.tag`, deviceID, noteID, tag)
	var me *driver.MySQLError
	if errors.As(err, &me) && me.Number == errnoFKViolation {
		return domain.ErrNotInList
	}
	return err
}

func (r *deviceMySQLRepo) RemoveTag(ctx context.Context, deviceID, noteID, tag string) error {
	if _, err := r.db.ExecContext(ctx, "DELETE FROM device_note_tags WHERE device_id = ? AND note_id = ? AND tag = ?", deviceID, noteID, tag); err != nil {
		return err
	}
	var n int
	if err := r.db.GetContext(ctx, &n, "SELECT COUNT(*) FROM device_notes WHERE device_id = ? AND note_id = ?", deviceID, noteID); err != nil {
		return err
	}
	if n == 0 {
		return domain.ErrNotInList
	}
	return nil
}

func (r *deviceMySQLRepo) ListTags(ctx context.Context, deviceID string) ([]domain.TagCount, error) {
	tags := []domain.TagCount{}
	// Hanya catatan yang belum kedaluwarsa, supaya jumlahnya sama dengan yang tampil di daftar
	err := r.db.SelectContext(ctx, &tags, `
		SELECT t.tag AS tag, COUNT(*) AS count
		FROM device_note_tags t
		JOIN notes n ON n.id = t.note_id
		WHERE t.device_id = ? AND (n.expires_at IS NULL OR n.expires_at > NOW())
		GROUP BY t.tag
		ORDER BY count DESC, t.tag`, deviceID)
	return tags, err
}
