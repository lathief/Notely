package usecase

import (
	"context"

	"notely/internal/domain"
)

type DeviceUsecase struct {
	repo domain.DeviceNoteRepository
}

func NewDeviceUsecase(repo domain.DeviceNoteRepository) *DeviceUsecase {
	return &DeviceUsecase{repo: repo}
}

// Touch mencatat catatan yang dibuka perangkat. deviceID kosong berarti klien tidak mengirim device ID: tidak ada yang dicatat.
func (u *DeviceUsecase) Touch(ctx context.Context, deviceID string, note *domain.Note) error {
	if deviceID == "" {
		return nil
	}
	id, err := domain.NormalizeDeviceID(deviceID)
	if err != nil {
		return err
	}
	return u.repo.Touch(ctx, id, note.ID, note.AccessMode)
}
