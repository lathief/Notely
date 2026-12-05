package mysql

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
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
	for _, table := range []string{"notes", "device_notes", "device_note_tags"} {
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
	for _, table := range []string{"notes", "device_notes", "device_note_tags"} {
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

// Catatan yang dibuka berurutan dalam hitungan milidetik harus tetap terurut (bukan acak per detik).
func TestDeviceNoteOrderHasSubSecondPrecision(t *testing.T) {
	db := newTestDB(t)
	if err := Migrate(db.DB); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	notes := NewNoteMySQLRepository(db)
	devices := NewDeviceNoteMySQLRepository(db)
	const dev = "123e4567-e89b-12d3-a456-426614174000"

	// Urutan id menaik = urutan dibuka. Hasil yang benar (terbaru dulu) berlawanan dengan tie-break id,
	// jadi bila presisi waktu hanya detik, tes ini gagal.
	ids := []string{"a1", "b2", "c3", "d4", "e5"}
	for _, id := range ids {
		if err := notes.Create(ctx, &domain.Note{ID: id, EditSlug: "e" + id, ViewSlug: "v" + id, Title: id, Version: 1, LastEditedAt: time.Now().UTC()}); err != nil {
			t.Fatal(err)
		}
		if err := devices.Touch(ctx, dev, id, domain.AccessModeEdit); err != nil {
			t.Fatal(err)
		}
		time.Sleep(5 * time.Millisecond)
	}
	items, _, err := devices.List(ctx, dev, domain.ListFilter{Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	for i, it := range items {
		if want := ids[len(ids)-1-i]; it.NoteID != want {
			t.Fatalf("urutan #%d = %s, want %s (terbaru dibuka lebih dulu)", i, it.NoteID, want)
		}
	}
}

func TestDeviceNoteListAndRemove(t *testing.T) {
	db := newTestDB(t)
	if err := Migrate(db.DB); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	notes := NewNoteMySQLRepository(db)
	devices := NewDeviceNoteMySQLRepository(db)
	const dev = "123e4567-e89b-12d3-a456-426614174000"
	const other = "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee"

	mk := func(id string) {
		t.Helper()
		if err := notes.Create(ctx, &domain.Note{ID: id, EditSlug: "e-" + id, ViewSlug: "v-" + id, Title: "Judul " + id, Version: 1, LastEditedAt: time.Now().UTC()}); err != nil {
			t.Fatal(err)
		}
	}
	for _, id := range []string{"n1", "n2", "n3", "n4"} {
		mk(id)
	}
	// waktu buka eksplisit supaya urutan pasti: n2 (terbaru), n1, n3(VIEW), n4 kedaluwarsa
	for _, e := range []struct {
		id   string
		role domain.AccessMode
		ago  int
	}{{"n1", domain.AccessModeEdit, 20}, {"n2", domain.AccessModeEdit, 10}, {"n3", domain.AccessModeView, 30}, {"n4", domain.AccessModeEdit, 5}} {
		if err := devices.Touch(ctx, dev, e.id, e.role); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec("UPDATE device_notes SET last_opened_at = NOW() - INTERVAL ? MINUTE WHERE device_id = ? AND note_id = ?", e.ago, dev, e.id); err != nil {
			t.Fatal(err)
		}
	}
	if err := devices.Touch(ctx, other, "n1", domain.AccessModeEdit); err != nil {
		t.Fatal(err)
	}
	past := time.Now().Add(-time.Hour)
	if err := notes.UpdateSettings(ctx, "n4", nil, &past); err != nil {
		t.Fatal(err)
	}
	hash := "x"
	if err := notes.UpdateSettings(ctx, "n2", &hash, nil); err != nil {
		t.Fatal(err)
	}

	items, total, err := devices.List(ctx, dev, domain.ListFilter{Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if total != 3 || len(items) != 3 {
		t.Fatalf("total=%d items=%d, want 3 (n4 kedaluwarsa disembunyikan)", total, len(items))
	}
	wantIDs := []string{"n2", "n1", "n3"}
	for i, id := range wantIDs {
		if items[i].NoteID != id {
			t.Fatalf("urutan #%d = %s, want %s", i, items[i].NoteID, id)
		}
	}
	if !items[0].IsProtected || items[1].IsProtected {
		t.Fatalf("is_protected salah: %+v", items)
	}
	if items[1].Slug != "e-n1" || items[2].Slug != "v-n3" || items[2].Role != domain.AccessModeView {
		t.Fatalf("slug mengikuti role: %+v", items)
	}

	page, total, err := devices.List(ctx, dev, domain.ListFilter{Limit: 1, Offset: 1})
	if err != nil || total != 3 || len(page) != 1 || page[0].NoteID != "n1" {
		t.Fatalf("paginasi: %+v total=%d err=%v", page, total, err)
	}

	if err := devices.Remove(ctx, other, "n2"); err != domain.ErrNotInList {
		t.Fatalf("perangkat lain: want ErrNotInList, got %v", err)
	}
	if err := devices.Remove(ctx, dev, "n1"); err != nil {
		t.Fatal(err)
	}
	if _, total, _ := devices.List(ctx, dev, domain.ListFilter{Limit: 10}); total != 2 {
		t.Fatalf("total setelah hapus = %d, want 2", total)
	}
	// relasi perangkat lain tidak ikut terhapus dan catatannya tetap ada
	if _, total, _ := devices.List(ctx, other, domain.ListFilter{Limit: 10}); total != 1 {
		t.Fatalf("daftar perangkat lain berubah: total=%d", total)
	}
	if _, err := notes.FindBySlug(ctx, "e-n1"); err != nil {
		t.Fatalf("catatan tidak boleh terhapus: %v", err)
	}
}

// Banyak permintaan paralel untuk catatan yang sama tidak boleh melewati batas tag.
func TestAddTagLimitHoldsUnderConcurrency(t *testing.T) {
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
	if err := devices.Touch(ctx, dev, "n1", domain.AccessModeEdit); err != nil {
		t.Fatal(err)
	}

	const workers = 30
	var wg sync.WaitGroup
	results := make(chan error, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			results <- devices.AddTag(ctx, dev, "n1", fmt.Sprintf("tag%02d", i))
		}(i)
	}
	wg.Wait()
	close(results)

	var ok, tooMany int
	for err := range results {
		switch {
		case err == nil:
			ok++
		case errors.Is(err, domain.ErrTooManyTags):
			tooMany++
		default:
			t.Fatalf("error tak terduga: %v", err)
		}
	}
	var stored int
	if err := db.Get(&stored, "SELECT COUNT(*) FROM device_note_tags WHERE note_id = 'n1'"); err != nil {
		t.Fatal(err)
	}
	if stored != domain.MaxTagsPerNote || ok != domain.MaxTagsPerNote || tooMany != workers-domain.MaxTagsPerNote {
		t.Fatalf("tersimpan=%d berhasil=%d ditolak=%d, want %d/%d/%d", stored, ok, tooMany, domain.MaxTagsPerNote, domain.MaxTagsPerNote, workers-domain.MaxTagsPerNote)
	}

	// tag yang sudah ada tetap diterima walau sudah di batas, dan tidak menambah baris
	if err := devices.AddTag(ctx, dev, "n1", "tag00"); err != nil && !errors.Is(err, domain.ErrTooManyTags) {
		t.Fatal(err)
	}
	var existing string
	_ = db.Get(&existing, "SELECT tag FROM device_note_tags WHERE note_id = 'n1' ORDER BY tag LIMIT 1")
	if err := devices.AddTag(ctx, dev, "n1", existing); err != nil {
		t.Fatalf("tag yang sudah ada harus idempoten di batas: %v", err)
	}
}

func TestDeviceNoteTags(t *testing.T) {
	db := newTestDB(t)
	if err := Migrate(db.DB); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	notes := NewNoteMySQLRepository(db)
	devices := NewDeviceNoteMySQLRepository(db)
	const dev = "123e4567-e89b-12d3-a456-426614174000"
	const other = "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee"

	for _, id := range []string{"n1", "n2", "n3"} {
		if err := notes.Create(ctx, &domain.Note{ID: id, EditSlug: "e-" + id, ViewSlug: "v-" + id, Title: id, Version: 1, LastEditedAt: time.Now().UTC()}); err != nil {
			t.Fatal(err)
		}
		if err := devices.Touch(ctx, dev, id, domain.AccessModeEdit); err != nil {
			t.Fatal(err)
		}
	}

	// tidak ada di daftar perangkat: ditolak sebagai ErrNotInList (bukan diam-diam diabaikan)
	if err := devices.AddTag(ctx, other, "n1", "x1"); !errors.Is(err, domain.ErrNotInList) {
		t.Fatalf("AddTag perangkat lain: want ErrNotInList, got %v", err)
	}
	if err := devices.RemoveTag(ctx, other, "n1", "x1"); !errors.Is(err, domain.ErrNotInList) {
		t.Fatalf("RemoveTag perangkat lain: want ErrNotInList, got %v", err)
	}

	for _, add := range [][2]string{{"n1", "kerja"}, {"n1", "kerja"}, {"n1", "urgent"}, {"n2", "kerja"}, {"n3", "pribadi"}} {
		if err := devices.AddTag(ctx, dev, add[0], add[1]); err != nil {
			t.Fatalf("AddTag %v: %v", add, err)
		}
	}
	tagsOf := func(noteID string) []string {
		t.Helper()
		items, _, err := devices.List(ctx, dev, domain.ListFilter{Limit: 100})
		if err != nil {
			t.Fatal(err)
		}
		for _, it := range items {
			if it.NoteID == noteID {
				return it.Tags
			}
		}
		return nil
	}
	if tags := tagsOf("n1"); len(tags) != 2 || tags[0] != "kerja" || tags[1] != "urgent" {
		t.Fatalf("tags n1 = %v (idempoten dan terurut)", tags)
	}

	items, total, err := devices.List(ctx, dev, domain.ListFilter{Tag: "kerja", Limit: 10})
	if err != nil || total != 2 || len(items) != 2 {
		t.Fatalf("filter kerja: total=%d items=%d err=%v", total, len(items), err)
	}
	for _, it := range items {
		if len(it.Tags) == 0 {
			t.Fatalf("Tags harus terisi: %+v", it)
		}
	}
	all, _, _ := devices.List(ctx, dev, domain.ListFilter{Limit: 10})
	for _, it := range all {
		if it.Tags == nil {
			t.Fatalf("Tags tidak boleh nil (JSON harus []): %+v", it)
		}
	}

	// n2 kedaluwarsa: tidak dihitung dan tidak tampil
	past := time.Now().Add(-time.Hour)
	if err := notes.UpdateSettings(ctx, "n2", nil, &past); err != nil {
		t.Fatal(err)
	}
	counts, err := devices.ListTags(ctx, dev)
	if err != nil {
		t.Fatal(err)
	}
	want := []domain.TagCount{{Tag: "kerja", Count: 1}, {Tag: "pribadi", Count: 1}, {Tag: "urgent", Count: 1}}
	if len(counts) != len(want) {
		t.Fatalf("counts = %+v, want %+v", counts, want)
	}
	for i := range want {
		if counts[i] != want[i] {
			t.Fatalf("counts[%d] = %+v, want %+v", i, counts[i], want[i])
		}
	}

	// melepas catatan dari daftar menghapus tag-nya (CASCADE)
	if err := devices.Remove(ctx, dev, "n1"); err != nil {
		t.Fatal(err)
	}
	var leftover int
	if err := db.Get(&leftover, "SELECT COUNT(*) FROM device_note_tags WHERE note_id = 'n1'"); err != nil || leftover != 0 {
		t.Fatalf("tag n1 seharusnya terhapus: count=%d err=%v", leftover, err)
	}
	if err := devices.RemoveTag(ctx, dev, "n3", "tidak-ada"); err != nil {
		t.Fatalf("RemoveTag untuk tag yang tidak ada harus idempoten: %v", err)
	}
}

func TestDeviceNoteSearch(t *testing.T) {
	db := newTestDB(t)
	if err := Migrate(db.DB); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	notes := NewNoteMySQLRepository(db)
	devices := NewDeviceNoteMySQLRepository(db)
	const dev = "123e4567-e89b-12d3-a456-426614174000"
	const other = "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee"

	mk := func(id, title, content, owner string) {
		t.Helper()
		if err := notes.Create(ctx, &domain.Note{ID: id, EditSlug: "e-" + id, ViewSlug: "v-" + id, Title: title, Version: 1, LastEditedAt: time.Now().UTC()}); err != nil {
			t.Fatal(err)
		}
		if _, err := notes.UpdateContent(ctx, id, title, content, 1); err != nil {
			t.Fatal(err)
		}
		if err := devices.Touch(ctx, owner, id, domain.AccessModeEdit); err != nil {
			t.Fatal(err)
		}
	}
	mk("n1", "Notulen rapat", "Rapat evaluasi kinerja bulanan tim pemasaran. Target kuartal ketiga tercapai.", dev)
	mk("n2", "Resep", "Nasi goreng kampung dengan telur dan kerupuk.", dev)
	mk("n3", "Belanja", "Daftar belanja mingguan: beras, minyak, gula.", dev)
	mk("n4", "Brankas", "kata sandi rahasiabanget tersimpan di sini", dev)
	mk("n5", "Rapat rahasia", "evaluasi milik perangkat lain", other)
	mk("n6", "Rapat lama", "evaluasi catatan kedaluwarsa", dev)

	hash := "x"
	if err := notes.UpdateSettings(ctx, "n4", &hash, nil); err != nil {
		t.Fatal(err)
	}
	past := time.Now().Add(-time.Hour)
	if err := notes.UpdateSettings(ctx, "n6", nil, &past); err != nil {
		t.Fatal(err)
	}

	search := func(q string, tag string) ([]domain.DeviceNoteItem, int) {
		t.Helper()
		terms, err := domain.SearchTerms(q)
		if err != nil {
			t.Fatalf("SearchTerms(%q): %v", q, err)
		}
		items, total, err := devices.List(ctx, dev, domain.ListFilter{Query: q, Terms: terms, Tag: tag, Limit: 20})
		if err != nil {
			t.Fatalf("List(%q): %v", q, err)
		}
		return items, total
	}
	ids := func(items []domain.DeviceNoteItem) string {
		out := ""
		for _, it := range items {
			out += it.NoteID + " "
		}
		return out
	}

	cases := []struct {
		name, q, want string
	}{
		{"kata utuh", "evaluasi", "n1 "},
		{"huruf besar", "EVALUASI", "n1 "},
		{"sebagian kata (ngram)", "evalu", "n1 "},
		{"frasa dua kata dalam satu catatan (AND)", "kinerja bulanan", "n1 "},
		{"dua istilah di catatan berbeda tidak cocok", "rapat nasi", ""},
		// "at", "an", "in" adalah stopword bawaan FULLTEXT InnoDB: kata-kata ini harus tetap ketemu
		{"kata berisi token stopword (rapat)", "rapat", "n1 "},
		{"kata berisi token stopword (mingguan)", "MINGGUAN", "n3 "},
		{"kata di judul", "notulen", "n1 "},
		{"isi catatan lain", "kampung", "n2 "},
		{"kata di tengah kalimat", "mingguan", "n3 "},
		{"tidak ada hasil", "tidakadakatanya", ""},
		{"tanda baca dan operator diabaikan", `+evaluasi -"kinerja" (*)`, "n1 "},
		{"hanya judul catatan berpassword", "brankas", "n4 "},
		{"isi catatan berpassword tidak boleh cocok", "rahasiabanget", ""},
		{"milik perangkat lain tidak bocor", "lain", ""},
		{"kedaluwarsa disembunyikan", "kedaluwarsa", ""},
	}
	for _, c := range cases {
		items, total := search(c.q, "")
		if got := ids(items); got != c.want || total != len(items) {
			t.Errorf("%s (%q): got [%s] total=%d, want [%s]", c.name, c.q, got, total, c.want)
		}
	}

	// cuplikan: ada di sekitar istilah untuk catatan terbuka, nil untuk catatan berpassword
	items, _ := search("kinerja", "")
	if len(items) != 1 || items[0].Snippet == nil || !strings.Contains(strings.ToLower(*items[0].Snippet), "kinerja") {
		t.Fatalf("snippet harus memuat istilah: %+v", items)
	}
	if len([]rune(*items[0].Snippet)) > snippetSize {
		t.Fatalf("snippet terlalu panjang: %d", len([]rune(*items[0].Snippet)))
	}
	items, _ = search("brankas", "")
	if len(items) != 1 || items[0].Snippet != nil || !items[0].IsProtected {
		t.Fatalf("catatan berpassword tidak boleh punya snippet: %+v", items)
	}

	// kombinasi dengan tag, paginasi, dan Tags tetap terisi
	if err := devices.AddTag(ctx, dev, "n1", "kerja"); err != nil {
		t.Fatal(err)
	}
	if err := devices.AddTag(ctx, dev, "n2", "kerja"); err != nil {
		t.Fatal(err)
	}
	items, total := search("rapat evaluasi", "kerja")
	if ids(items) != "n1 " || total != 1 || len(items[0].Tags) != 1 {
		t.Fatalf("query + tag: [%s] total=%d", ids(items), total)
	}
	if items, total := search("evaluasi", "tidak-ada-tag"); len(items) != 0 || total != 0 {
		t.Fatalf("tag tidak cocok: %d %d", len(items), total)
	}
	page, total, err := devices.List(ctx, dev, domain.ListFilter{Terms: []string{"rapat"}, Limit: 1, Offset: 5})
	if err != nil || total != 1 || len(page) != 0 {
		t.Fatalf("offset di luar jangkauan: total=%d items=%d err=%v", total, len(page), err)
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
