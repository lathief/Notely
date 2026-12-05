package mysql

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"notely/internal/domain"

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

const (
	isOpen      = `(n.password_hash IS NULL OR n.password_hash = '')`
	snippetSize = 160
	snippetLead = 60 // karakter sebelum kemunculan pertama istilah
)

// likePattern membungkus istilah untuk LIKE. Istilah hanya berisi huruf/angka (lihat domain.SearchTerms),
// jadi tidak mengandung % atau _ dan tidak perlu di-escape. Pencocokan tidak membedakan huruf besar/kecil
// dan aksen karena collation utf8mb4_unicode_ci.
//
// shortcut: LIKE memindai judul dan isi catatan milik satu perangkat, bukan indeks. Cukup untuk puluhan hingga
// ratusan catatan per perangkat. FULLTEXT ngram InnoDB sengaja tidak dipakai: stopword bawaannya (bahasa Inggris)
// ikut membuang token 2 karakter seperti "at", "an", "in" sehingga kata Indonesia seperti "rapat" tidak ketemu
// kecuali server dijalankan dengan innodb_ft_enable_stopword=OFF sebelum indeks dibuat.
// Upgrade bila pencarian mulai lambat.
func likePattern(term string) string { return "%" + term + "%" }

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
	// Semua istilah harus muncul. Catatan berpassword hanya dicocokkan lewat judul: isinya tidak boleh bocor lewat hasil.
	for _, term := range f.Terms {
		q += ` AND (n.title LIKE ? OR (` + isOpen + ` AND n.content LIKE ?))`
		args = append(args, likePattern(term), likePattern(term))
	}
	return q, args
}

func (r *deviceMySQLRepo) List(ctx context.Context, deviceID string, f domain.ListFilter) ([]domain.DeviceNoteItem, int, error) {
	from, args := listFrom(deviceID, f)

	var total int
	if err := r.db.GetContext(ctx, &total, "SELECT COUNT(*) "+from, args...); err != nil {
		return nil, 0, err
	}

	selectExtra, order := "", "d.last_opened_at DESC, n.id"
	var selectArgs []any
	if len(f.Terms) > 0 {
		// score: jumlah istilah yang ada di judul (judul didahulukan). snippet: potongan isi di sekitar
		// istilah pertama, NULL untuk catatan berpassword.
		hits := make([]string, len(f.Terms))
		for i, term := range f.Terms {
			hits[i] = "(n.title LIKE ?)"
			selectArgs = append(selectArgs, likePattern(term))
		}
		selectExtra = `,
		       (` + strings.Join(hits, " + ") + `) AS score,
		       IF(` + isOpen + `, SUBSTRING(n.content, GREATEST(LOCATE(?, n.content) - ?, 1), ?), NULL) AS snippet`
		selectArgs = append(selectArgs, f.Terms[0], snippetLead, snippetSize)
		order = "score DESC, " + order
	}

	items := []domain.DeviceNoteItem{}
	query := `
		SELECT n.id AS note_id,
		       IF(d.role = 'EDIT', n.edit_slug, n.view_slug) AS slug,
		       d.role AS role,
		       n.title AS title,
		       (n.password_hash IS NOT NULL AND n.password_hash <> '') AS is_protected,
		       n.expires_at AS expires_at,
		       n.last_edited_at AS last_edited_at,
		       d.last_opened_at AS last_opened_at` + selectExtra + from + `
		ORDER BY ` + order + `
		LIMIT ? OFFSET ?`
	all := append(append(selectArgs, args...), f.Limit, f.Offset)
	// score hanya dipakai untuk ORDER BY, jadi dibuang dari hasil lewat struct (sqlx menolak kolom tanpa field)
	rows, err := r.db.QueryxContext(ctx, query, all...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	for rows.Next() {
		var it struct {
			domain.DeviceNoteItem
			Score *float64 `db:"score"`
		}
		if err := rows.StructScan(&it); err != nil {
			return nil, 0, err
		}
		items = append(items, it.DeviceNoteItem)
	}
	if err := rows.Err(); err != nil {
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
			last_opened_at = CURRENT_TIMESTAMP(3)
	`, deviceID, noteID, string(role))
	return err
}

// AddTag mengunci baris device_notes (FOR UPDATE) selama menghitung dan menyisipkan, sehingga permintaan paralel
// untuk catatan yang sama berjalan bergantian dan batas MaxTagsPerNote tidak bisa dilewati.
func (r *deviceMySQLRepo) AddTag(ctx context.Context, deviceID, noteID, tag string) (err error) {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	var locked int
	if err = tx.GetContext(ctx, &locked, "SELECT 1 FROM device_notes WHERE device_id = ? AND note_id = ? FOR UPDATE", deviceID, noteID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			err = domain.ErrNotInList
		}
		return err
	}

	var exists, count int
	if err = tx.GetContext(ctx, &exists, "SELECT COUNT(*) FROM device_note_tags WHERE device_id = ? AND note_id = ? AND tag = ?", deviceID, noteID, tag); err != nil {
		return err
	}
	if exists == 0 {
		if err = tx.GetContext(ctx, &count, "SELECT COUNT(*) FROM device_note_tags WHERE device_id = ? AND note_id = ?", deviceID, noteID); err != nil {
			return err
		}
		if count >= domain.MaxTagsPerNote {
			err = domain.ErrTooManyTags
			return err
		}
		if _, err = tx.ExecContext(ctx, "INSERT INTO device_note_tags (device_id, note_id, tag) VALUES (?, ?, ?)", deviceID, noteID, tag); err != nil {
			return err
		}
	}
	return tx.Commit()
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
