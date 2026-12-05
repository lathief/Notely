package mysql

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"notely/internal/domain"

	drv "github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"
)

// newTestDB membuat database sementara di server dari TEST_MYSQL_DSN dan menghapusnya setelah test.
// Test dilewati bila variabel tidak di-set (contoh: root:secret@tcp(127.0.0.1:3307)/?parseTime=true).
func newTestDB(t *testing.T) *sqlx.DB {
	t.Helper()
	dsn := os.Getenv("TEST_MYSQL_DSN")
	if dsn == "" {
		t.Skip("TEST_MYSQL_DSN tidak di-set")
	}
	cfg, err := drv.ParseDSN(dsn)
	if err != nil {
		t.Fatal(err)
	}
	admin, err := sqlx.Connect("mysql", cfg.FormatDSN())
	if err != nil {
		t.Fatal(err)
	}
	name := fmt.Sprintf("notely_test_%d", time.Now().UnixNano())
	if _, err := admin.Exec("CREATE DATABASE " + name + " CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci"); err != nil {
		t.Fatal(err)
	}
	cfg.DBName = name
	db, err := sqlx.Connect("mysql", cfg.FormatDSN())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = db.Close()
		_, _ = admin.Exec("DROP DATABASE " + name)
		_ = admin.Close()
	})
	return db
}

func tableExists(t *testing.T, db *sqlx.DB, table string) bool {
	t.Helper()
	var n int
	if err := db.Get(&n, "SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = DATABASE() AND table_name = ?", table); err != nil {
		t.Fatal(err)
	}
	return n == 1
}

func TestMigrateUpDown(t *testing.T) {
	db := newTestDB(t)

	for i := 0; i < 2; i++ { // panggilan kedua harus idempoten
		if err := Migrate(db.DB); err != nil {
			t.Fatalf("up #%d: %v", i+1, err)
		}
	}
	for _, table := range []string{"notes", "device_notes"} {
		if !tableExists(t, db, table) {
			t.Fatalf("tabel %s tidak dibuat", table)
		}
	}

	m, err := newMigrator(db.DB)
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Down(); err != nil {
		t.Fatalf("down: %v", err)
	}
	for _, table := range []string{"notes", "device_notes"} {
		if tableExists(t, db, table) {
			t.Fatalf("tabel %s seharusnya terhapus setelah down", table)
		}
	}
}

// Database lama dibuat lewat docker-entrypoint-initdb.d (tabel ada, tanpa schema_migrations).
func TestMigrateOnLegacyDatabase(t *testing.T) {
	db := newTestDB(t)
	legacy, err := os.ReadFile("../../../migrations/000001_create_notes_table.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(string(legacy)); err != nil {
		t.Fatal(err)
	}
	if err := Migrate(db.DB); err != nil {
		t.Fatalf("migrasi di DB lama gagal: %v", err)
	}
}

func TestDeviceNoteTouch(t *testing.T) {
	db := newTestDB(t)
	if err := Migrate(db.DB); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	notes := NewNoteMySQLRepository(db)
	devices := NewDeviceNoteMySQLRepository(db)
	const dev = "123e4567-e89b-12d3-a456-426614174000"

	if err := notes.Create(ctx, &domain.Note{ID: "n1", EditSlug: "e1", ViewSlug: "v1", Title: "T", Version: 1, LastEditedAt: time.Now().UTC()}); err != nil {
		t.Fatal(err)
	}
	row := func() (role string, opened time.Time) {
		t.Helper()
		if err := db.QueryRow("SELECT role, last_opened_at FROM device_notes WHERE device_id = ? AND note_id = 'n1'", dev).Scan(&role, &opened); err != nil {
			t.Fatal(err)
		}
		return
	}

	if err := devices.Touch(ctx, dev, "n1", domain.AccessModeView); err != nil {
		t.Fatal(err)
	}
	if role, _ := row(); role != "VIEW" {
		t.Fatalf("role = %s, want VIEW", role)
	}

	// naik ke EDIT, lalu tidak turun lagi, dan hanya ada satu baris
	if err := devices.Touch(ctx, dev, "n1", domain.AccessModeEdit); err != nil {
		t.Fatal(err)
	}
	if err := devices.Touch(ctx, dev, "n1", domain.AccessModeView); err != nil {
		t.Fatal(err)
	}
	if role, _ := row(); role != "EDIT" {
		t.Fatalf("role = %s, want EDIT", role)
	}
	var count int
	if err := db.Get(&count, "SELECT COUNT(*) FROM device_notes"); err != nil || count != 1 {
		t.Fatalf("count=%d err=%v, want 1", count, err)
	}

	// catatan kedaluwarsa dihapus worker: relasinya ikut terhapus (ON DELETE CASCADE)
	past := time.Now().Add(-time.Hour)
	if err := notes.UpdateSettings(ctx, "n1", nil, &past); err != nil {
		t.Fatal(err)
	}
	if _, err := notes.DeleteExpired(ctx); err != nil {
		t.Fatal(err)
	}
	if err := db.Get(&count, "SELECT COUNT(*) FROM device_notes"); err != nil || count != 0 {
		t.Fatalf("relasi seharusnya ikut terhapus: count=%d err=%v", count, err)
	}

	// relasi ke catatan yang tidak ada ditolak oleh foreign key
	if err := devices.Touch(ctx, dev, "tidak-ada", domain.AccessModeEdit); err == nil {
		t.Fatal("harus gagal untuk note_id yang tidak ada")
	}
}

func TestNoteRepository(t *testing.T) {
	db := newTestDB(t)
	if err := Migrate(db.DB); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	repo := NewNoteMySQLRepository(db)

	now := time.Now().UTC()
	n := &domain.Note{ID: "id-1", EditSlug: "edit", ViewSlug: "view", Title: "T", Version: 1, LastEditedAt: now}
	if err := repo.Create(ctx, n); err != nil {
		t.Fatal(err)
	}

	view, err := repo.FindBySlug(ctx, "view")
	if err != nil || view.AccessMode != domain.AccessModeView || view.EditSlug != "" {
		t.Fatalf("view: %+v err=%v", view, err)
	}
	if _, err := repo.FindBySlug(ctx, "nope"); !errors.Is(err, domain.ErrNoteNotFound) {
		t.Fatalf("want ErrNoteNotFound, got %v", err)
	}

	if v, err := repo.UpdateContent(ctx, "id-1", "Baru", "isi", 1); err != nil || v != 2 {
		t.Fatalf("v=%d err=%v", v, err)
	}
	if _, err := repo.UpdateContent(ctx, "id-1", "x", "y", 1); !errors.Is(err, domain.ErrVersionConflict) {
		t.Fatalf("want ErrVersionConflict, got %v", err)
	}

	past := time.Now().Add(-time.Hour)
	if err := repo.UpdateSettings(ctx, "id-1", nil, &past); err != nil {
		t.Fatal(err)
	}
	if deleted, err := repo.DeleteExpired(ctx); err != nil || deleted != 1 {
		t.Fatalf("deleted=%d err=%v", deleted, err)
	}
}
