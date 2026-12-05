package usecase

import (
	"context"
	"strings"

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
	if f.Tag != "" {
		if f.Tag, err = domain.NormalizeTag(f.Tag); err != nil {
			return nil, err
		}
	}
	if strings.TrimSpace(f.Query) != "" {
		if f.Terms, err = domain.SearchTerms(f.Query); err != nil {
			return nil, err
		}
	}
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

// AddTag menambah tag (dinormalkan) ke catatan dan mengembalikan bentuk tersimpannya. Idempoten.
func (u *DeviceUsecase) AddTag(ctx context.Context, deviceID, noteID, rawTag string) (string, error) {
	id, err := domain.NormalizeDeviceID(deviceID)
	if err != nil {
		return "", err
	}
	tag, err := domain.NormalizeTag(rawTag)
	if err != nil {
		return "", err
	}
	existing, err := u.repo.NoteTags(ctx, id, noteID)
	if err != nil {
		return "", err
	}
	for _, t := range existing {
		if t == tag {
			return tag, nil
		}
	}
	// shortcut: cek batas dan insert tidak atomik, permintaan paralel dari satu perangkat bisa melebihi
	// batas beberapa tag. Cukup untuk batas kenyamanan ini; ganti dengan INSERT bersyarat bila jadi batas keamanan.
	if len(existing) >= domain.MaxTagsPerNote {
		return "", domain.ErrTooManyTags
	}
	return tag, u.repo.AddTag(ctx, id, noteID, tag)
}

func (u *DeviceUsecase) RemoveTag(ctx context.Context, deviceID, noteID, rawTag string) error {
	id, err := domain.NormalizeDeviceID(deviceID)
	if err != nil {
		return err
	}
	tag, err := domain.NormalizeTag(rawTag)
	if err != nil {
		return err
	}
	return u.repo.RemoveTag(ctx, id, noteID, tag)
}

func (u *DeviceUsecase) ListTags(ctx context.Context, deviceID string) ([]domain.TagCount, error) {
	id, err := domain.NormalizeDeviceID(deviceID)
	if err != nil {
		return nil, err
	}
	return u.repo.ListTags(ctx, id)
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
