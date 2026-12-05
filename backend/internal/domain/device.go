package domain

import (
	"context"
	"errors"
	"regexp"
	"strings"
)

var ErrInvalidDeviceID = errors.New("invalid device id")

var deviceIDPattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// NormalizeDeviceID menerima UUID (huruf besar atau kecil) dan mengembalikan bentuk kanonik huruf kecil.
// Device ID bukan kredensial akun: siapa pun yang memegangnya bisa membaca daftar catatan perangkat itu.
func NormalizeDeviceID(s string) (string, error) {
	id := strings.ToLower(strings.TrimSpace(s))
	if !deviceIDPattern.MatchString(id) {
		return "", ErrInvalidDeviceID
	}
	return id, nil
}

// DeviceNoteRepository menyimpan relasi antara perangkat (device ID) dan catatan yang pernah dibuat atau dibuka.
type DeviceNoteRepository interface {
	// Touch mencatat bahwa perangkat membuka catatan. Role EDIT tidak pernah diturunkan menjadi VIEW.
	Touch(ctx context.Context, deviceID, noteID string, role AccessMode) error
}
