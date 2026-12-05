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
