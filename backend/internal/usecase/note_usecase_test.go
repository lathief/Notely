package usecase_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"notely/internal/domain"
	"notely/internal/testutil"
	"notely/internal/usecase"
)

func newUC(t *testing.T) (*usecase.NoteUsecase, *testutil.MemRepo) {
	t.Helper()
	repo := testutil.NewMemRepo()
	return usecase.NewNoteUsecase(repo), repo
}

func TestCreateNote(t *testing.T) {
	uc, repo := newUC(t)
	n, err := uc.CreateNote(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(n.EditSlug) != 12 || len(n.ViewSlug) != 12 || n.EditSlug == n.ViewSlug {
		t.Fatalf("slug tidak valid: edit=%q view=%q", n.EditSlug, n.ViewSlug)
	}
	if n.Version != 1 || n.AccessMode != domain.AccessModeEdit || n.Title != "Untitled Note" {
		t.Fatalf("nilai awal salah: %+v", n)
	}
	if _, ok := repo.Notes[n.ID]; !ok {
		t.Fatal("catatan tidak tersimpan di repository")
	}
}

func TestGetBySlug(t *testing.T) {
	ctx := context.Background()
	uc, repo := newUC(t)
	n, _ := uc.CreateNote(ctx)

	if _, err := uc.GetBySlug(ctx, "tidak-ada"); !errors.Is(err, domain.ErrNoteNotFound) {
		t.Fatalf("want ErrNoteNotFound, got %v", err)
	}

	view, err := uc.GetBySlug(ctx, n.ViewSlug)
	if err != nil {
		t.Fatal(err)
	}
	if view.AccessMode != domain.AccessModeView || view.EditSlug != "" {
		t.Fatalf("slug view tidak boleh membocorkan edit_slug: %+v", view)
	}

	past := time.Now().Add(-time.Minute)
	repo.Notes[n.ID].ExpiresAt = &past
	if _, err := uc.GetBySlug(ctx, n.EditSlug); !errors.Is(err, domain.ErrNoteExpired) {
		t.Fatalf("want ErrNoteExpired, got %v", err)
	}
}

func TestPasswordFlow(t *testing.T) {
	ctx := context.Background()
	uc, _ := newUC(t)
	n, _ := uc.CreateNote(ctx)

	if ok, err := uc.VerifyPassword(ctx, n.EditSlug, "apa-saja"); err != nil || !ok {
		t.Fatalf("catatan tanpa password harus lolos: ok=%v err=%v", ok, err)
	}

	pw := "rahasia12"
	if err := uc.UpdateSettings(ctx, n.EditSlug, &pw, nil); err != nil {
		t.Fatal(err)
	}
	if ok, _ := uc.VerifyPassword(ctx, n.ViewSlug, "rahasia12"); !ok {
		t.Fatal("password benar ditolak")
	}
	if ok, _ := uc.VerifyPassword(ctx, n.ViewSlug, "salah"); ok {
		t.Fatal("password salah diterima")
	}

	empty := ""
	if err := uc.UpdateSettings(ctx, n.EditSlug, &empty, nil); err != nil {
		t.Fatal(err)
	}
	got, _ := uc.GetBySlug(ctx, n.EditSlug)
	if got.IsProtected {
		t.Fatal("password seharusnya terhapus")
	}
}

func TestUpdateSettings(t *testing.T) {
	ctx := context.Background()
	uc, _ := newUC(t)
	n, _ := uc.CreateNote(ctx)

	pw := "x"
	if err := uc.UpdateSettings(ctx, n.ViewSlug, &pw, nil); !errors.Is(err, domain.ErrUnauthorized) {
		t.Fatalf("slug view tidak boleh mengubah pengaturan, got %v", err)
	}

	ttl := 2
	if err := uc.UpdateSettings(ctx, n.EditSlug, nil, &ttl); err != nil {
		t.Fatal(err)
	}
	got, _ := uc.GetBySlug(ctx, n.EditSlug)
	if got.ExpiresAt == nil || time.Until(*got.ExpiresAt) < time.Hour || time.Until(*got.ExpiresAt) > 2*time.Hour+time.Minute {
		t.Fatalf("expires_at tidak sesuai ttl 2 jam: %v", got.ExpiresAt)
	}
}

func TestUpdateSettingsKeepsUnspecifiedValues(t *testing.T) {
	ctx := context.Background()
	uc, _ := newUC(t)
	n, _ := uc.CreateNote(ctx)

	pw, ttl := "rahasia12", 24
	if err := uc.UpdateSettings(ctx, n.EditSlug, &pw, &ttl); err != nil {
		t.Fatal(err)
	}

	// tidak mengirim apa pun: password dan ttl lama tetap
	if err := uc.UpdateSettings(ctx, n.EditSlug, nil, nil); err != nil {
		t.Fatal(err)
	}
	got, _ := uc.GetBySlug(ctx, n.EditSlug)
	if !got.IsProtected || got.ExpiresAt == nil {
		t.Fatalf("nilai lama hilang: protected=%v expires=%v", got.IsProtected, got.ExpiresAt)
	}
	if ok, _ := uc.VerifyPassword(ctx, n.EditSlug, "rahasia12"); !ok {
		t.Fatal("password lama harus tetap berlaku")
	}

	// ttl 0 hanya menghapus kedaluwarsa, password tetap
	zero := 0
	if err := uc.UpdateSettings(ctx, n.EditSlug, nil, &zero); err != nil {
		t.Fatal(err)
	}
	got, _ = uc.GetBySlug(ctx, n.EditSlug)
	if got.ExpiresAt != nil || !got.IsProtected {
		t.Fatalf("ttl 0 harus menghapus kedaluwarsa saja: protected=%v expires=%v", got.IsProtected, got.ExpiresAt)
	}
}

func TestSaveContentRejectsOversized(t *testing.T) {
	ctx := context.Background()
	uc, _ := newUC(t)
	n, _ := uc.CreateNote(ctx)

	if _, err := uc.SaveContent(ctx, n.ID, "t", strings.Repeat("a", domain.MaxContentBytes+1), 1); !errors.Is(err, domain.ErrContentTooLarge) {
		t.Fatalf("want ErrContentTooLarge, got %v", err)
	}
	// batas judul dihitung per karakter, bukan byte
	if _, err := uc.SaveContent(ctx, n.ID, strings.Repeat("é", domain.MaxTitleRunes), "x", 1); err != nil {
		t.Fatalf("judul 255 karakter multibyte harus lolos: %v", err)
	}
	if _, err := uc.SaveContent(ctx, n.ID, strings.Repeat("é", domain.MaxTitleRunes+1), "x", 2); !errors.Is(err, domain.ErrTitleTooLong) {
		t.Fatalf("want ErrTitleTooLong, got %v", err)
	}
}

func TestSaveContent(t *testing.T) {
	ctx := context.Background()
	uc, repo := newUC(t)
	n, _ := uc.CreateNote(ctx)

	v, err := uc.SaveContent(ctx, n.ID, "", "halo", 1)
	if err != nil || v != 2 {
		t.Fatalf("v=%d err=%v", v, err)
	}
	if repo.Notes[n.ID].Title != "Untitled Note" {
		t.Fatal("judul kosong harus jadi Untitled Note")
	}
	if _, err := uc.SaveContent(ctx, n.ID, "t", "x", 1); !errors.Is(err, domain.ErrVersionConflict) {
		t.Fatalf("versi usang harus konflik, got %v", err)
	}
}

func TestUpdateSettingsValidation(t *testing.T) {
	ctx := context.Background()
	uc, _ := newUC(t)
	n, _ := uc.CreateNote(ctx)

	shortPw := "1234567"
	if err := uc.UpdateSettings(ctx, n.EditSlug, &shortPw, nil); !errors.Is(err, domain.ErrInvalidPasswordLength) {
		t.Fatalf("password 7 byte harus ditolak: got %v", err)
	}
	longPw := strings.Repeat("a", domain.MaxPasswordBytes+1)
	if err := uc.UpdateSettings(ctx, n.EditSlug, &longPw, nil); !errors.Is(err, domain.ErrInvalidPasswordLength) {
		t.Fatalf("password 73 byte harus ditolak: got %v", err)
	}
	exactPw := strings.Repeat("a", domain.MaxPasswordBytes)
	if err := uc.UpdateSettings(ctx, n.EditSlug, &exactPw, nil); err != nil {
		t.Fatalf("password tepat 72 byte harus diterima: got %v", err)
	}

	for _, badTTL := range []int{-1, domain.MaxTTLHours + 1, 2562048} {
		ttl := badTTL
		if err := uc.UpdateSettings(ctx, n.EditSlug, nil, &ttl); !errors.Is(err, domain.ErrInvalidTTL) {
			t.Fatalf("ttl=%d harus ditolak: got %v", badTTL, err)
		}
	}
	maxTTL := domain.MaxTTLHours
	if err := uc.UpdateSettings(ctx, n.EditSlug, nil, &maxTTL); err != nil {
		t.Fatalf("ttl=%d harus diterima: got %v", maxTTL, err)
	}
}
