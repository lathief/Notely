package usecase_test

import (
	"context"
	"errors"
	"testing"

	"notely/internal/domain"
	"notely/internal/testutil"
	"notely/internal/usecase"
)

const devA = "123e4567-e89b-12d3-a456-426614174000"

func newDeviceUC() (*usecase.DeviceUsecase, *testutil.MemDeviceRepo, *testutil.MemRepo) {
	notes := testutil.NewMemRepo()
	devices := testutil.NewMemDeviceRepo(notes)
	return usecase.NewDeviceUsecase(devices), devices, notes
}

func TestTouchRecordsNote(t *testing.T) {
	uc, devices, _ := newDeviceUC()
	note := &domain.Note{ID: "n1", AccessMode: domain.AccessModeView}

	// huruf besar dinormalkan ke huruf kecil
	if err := uc.Touch(context.Background(), "123E4567-E89B-12D3-A456-426614174000", note); err != nil {
		t.Fatal(err)
	}
	e, ok := devices.Get(devA, "n1")
	if !ok || e.Role != domain.AccessModeView {
		t.Fatalf("relasi tidak tercatat: %+v ok=%v", e, ok)
	}
}

func TestTouchNeverDowngradesEdit(t *testing.T) {
	uc, devices, _ := newDeviceUC()
	ctx := context.Background()
	_ = uc.Touch(ctx, devA, &domain.Note{ID: "n1", AccessMode: domain.AccessModeView})
	_ = uc.Touch(ctx, devA, &domain.Note{ID: "n1", AccessMode: domain.AccessModeEdit})
	_ = uc.Touch(ctx, devA, &domain.Note{ID: "n1", AccessMode: domain.AccessModeView})

	if e, _ := devices.Get(devA, "n1"); e.Role != domain.AccessModeEdit {
		t.Fatalf("role = %s, want EDIT", e.Role)
	}
}

func TestListAndRemove(t *testing.T) {
	uc, _, notes := newDeviceUC()
	ctx := context.Background()
	_ = notes.Create(ctx, &domain.Note{ID: "n1", EditSlug: "e1", ViewSlug: "v1", Title: "Satu"})
	_ = uc.Touch(ctx, devA, &domain.Note{ID: "n1", AccessMode: domain.AccessModeEdit})

	page, err := uc.List(ctx, devA, domain.ListFilter{Limit: 1000, Offset: -1})
	if err != nil {
		t.Fatal(err)
	}
	if page.Limit != domain.MaxPageSize || page.Offset != 0 || page.Total != 1 || page.Items[0].Slug != "e1" {
		t.Fatalf("hasil tidak sesuai: %+v", page)
	}

	if err := uc.Remove(ctx, devA, "n1"); err != nil {
		t.Fatal(err)
	}
	if err := uc.Remove(ctx, devA, "n1"); !errors.Is(err, domain.ErrNotInList) {
		t.Fatalf("want ErrNotInList, got %v", err)
	}
	if _, err := uc.List(ctx, "bukan-uuid", domain.ListFilter{}); !errors.Is(err, domain.ErrInvalidDeviceID) {
		t.Fatalf("want ErrInvalidDeviceID, got %v", err)
	}
}

func TestTouchWithoutOrInvalidDeviceID(t *testing.T) {
	uc, devices, _ := newDeviceUC()
	note := &domain.Note{ID: "n1", AccessMode: domain.AccessModeEdit}

	if err := uc.Touch(context.Background(), "", note); err != nil {
		t.Fatalf("tanpa device ID harus no-op, got %v", err)
	}
	if err := uc.Touch(context.Background(), "bukan-uuid", note); !errors.Is(err, domain.ErrInvalidDeviceID) {
		t.Fatalf("want ErrInvalidDeviceID, got %v", err)
	}
	if len(devices.Entries) != 0 {
		t.Fatalf("tidak boleh ada relasi tercatat: %+v", devices.Entries)
	}
}
