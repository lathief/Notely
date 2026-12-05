package http_test

import (
	"context"
	"errors"

	"notely/internal/domain"
)

// failingDeviceRepo selalu gagal dengan pesan yang tidak boleh sampai ke klien.
type failingDeviceRepo struct{}

var errSecret = errors.New("dial tcp 10.0.0.5:3306: password=hunter2")

func (failingDeviceRepo) Touch(context.Context, string, string, domain.AccessMode) error {
	return errSecret
}

func (failingDeviceRepo) List(context.Context, string, domain.ListFilter) ([]domain.DeviceNoteItem, int, error) {
	return nil, 0, errSecret
}

func (failingDeviceRepo) Remove(context.Context, string, string) error { return errSecret }

func (failingDeviceRepo) NoteTags(context.Context, string, string) ([]string, error) {
	return nil, errSecret
}

func (failingDeviceRepo) AddTag(context.Context, string, string, string) error { return errSecret }

func (failingDeviceRepo) RemoveTag(context.Context, string, string, string) error { return errSecret }

func (failingDeviceRepo) ListTags(context.Context, string) ([]domain.TagCount, error) {
	return nil, errSecret
}
