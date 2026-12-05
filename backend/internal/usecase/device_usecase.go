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

type DeviceNotePage struct {
	Items  []domain.DeviceNoteItem `json:"items"`
	Total  int                     `json:"total"`
	Limit  int                     `json:"limit"`
	Offset int                     `json:"offset"`
}

func (u *DeviceUsecase) List(ctx context.Context, deviceID string, f domain.ListFilter) (*DeviceNotePage, error) {
	id, err := domain.NormalizeDeviceID(deviceID)
	if err != nil {
		return nil, err
	}
	f = f.Normalized()
	items, total, err := u.repo.List(ctx, id, f)
	if err != nil {
		return nil, err
	}
	return &DeviceNotePage{Items: items, Total: total, Limit: f.Limit, Offset: f.Offset}, nil
}

func (u *DeviceUsecase) Remove(ctx context.Context, deviceID, noteID string) error {
	id, err := domain.NormalizeDeviceID(deviceID)
	if err != nil {
		return err
	}
	return u.repo.Remove(ctx, id, noteID)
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
