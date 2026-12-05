package domain

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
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

var ErrNotInList = errors.New("note is not in the device list")

const (
	DefaultPageSize = 20
	MaxPageSize     = 100
)

// DeviceNoteItem adalah satu baris daftar catatan sebuah perangkat.
type DeviceNoteItem struct {
	NoteID string `db:"note_id" json:"note_id"`
	// Slug adalah edit_slug bila perangkat pernah mengedit, selain itu view_slug.
	Slug         string     `db:"slug" json:"slug"`
	Role         AccessMode `db:"role" json:"role"`
	Title        string     `db:"title" json:"title"`
	IsProtected  bool       `db:"is_protected" json:"is_protected"`
	ExpiresAt    *time.Time `db:"expires_at" json:"expires_at"`
	LastEditedAt time.Time  `db:"last_edited_at" json:"last_edited_at"`
	LastOpenedAt time.Time  `db:"last_opened_at" json:"last_opened_at"`
	Tags         []string   `db:"-" json:"tags"`
	// Snippet hanya ada pada hasil pencarian untuk catatan tanpa password (isi catatan berpassword tidak dibuka).
	Snippet *string `db:"snippet" json:"snippet,omitempty"`
}

type ListFilter struct {
	// Tag (sudah dinormalkan) membatasi hasil ke catatan yang diberi tag itu oleh perangkat ini. Kosong = semua.
	Tag string
	// Query adalah masukan pencarian mentah dari pengguna. Usecase mengubahnya menjadi Terms.
	Query string
	// Terms (hasil SearchTerms) harus muncul semua pada judul/isi catatan. Kosong = tidak mencari.
	Terms  []string
	Limit  int
	Offset int
}

var ErrQueryTooShort = errors.New("search query too short")

const (
	MinTermRunes = 2 // ngram_token_size MySQL bawaan: istilah 1 karakter tidak bisa dicari lewat FULLTEXT
	MaxTerms     = 5
	MaxTermRunes = 50
)

// SearchTerms memecah masukan pencarian menjadi istilah huruf/angka. Tanda baca dan operator boolean FULLTEXT
// (+ - < > ( ) ~ * " @) bertindak sebagai pemisah, jadi masukan pengguna tidak bisa mengubah makna query.
// Istilah di bawah 2 karakter dibuang, maksimum 5 istilah.
func SearchTerms(q string) ([]string, error) {
	var terms []string
	for _, raw := range strings.FieldsFunc(q, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsNumber(r) }) {
		runes := []rune(raw)
		if len(runes) < MinTermRunes {
			continue
		}
		if len(runes) > MaxTermRunes {
			raw = string(runes[:MaxTermRunes])
		}
		terms = append(terms, raw)
		if len(terms) == MaxTerms {
			break
		}
	}
	if len(terms) == 0 {
		return nil, ErrQueryTooShort
	}
	return terms, nil
}

var (
	ErrInvalidTag  = errors.New("invalid tag")
	ErrTooManyTags = errors.New("too many tags on note")
)

const (
	MaxTagsPerNote = 10
	MaxTagRunes    = 32
)

var tagPattern = regexp.MustCompile(`^[\p{L}\p{N}_-]+$`)

// NormalizeTag mengubah masukan pengguna menjadi bentuk tersimpan: huruf kecil, tanpa awalan #,
// spasi menjadi "-". Hanya huruf, angka, "_" dan "-" yang diizinkan, maksimum 32 karakter.
func NormalizeTag(s string) (string, error) {
	tag := strings.TrimPrefix(strings.TrimSpace(s), "#")
	tag = strings.Join(strings.Fields(strings.ToLower(tag)), "-")
	if n := utf8.RuneCountInString(tag); n == 0 || n > MaxTagRunes || !tagPattern.MatchString(tag) {
		return "", ErrInvalidTag
	}
	return tag, nil
}

// TagCount adalah satu tag beserta jumlah catatan (yang masih berlaku) milik perangkat yang memakainya.
type TagCount struct {
	Tag   string `db:"tag" json:"tag"`
	Count int    `db:"count" json:"count"`
}

// Normalized membatasi ukuran halaman agar satu permintaan tidak menarik terlalu banyak baris.
func (f ListFilter) Normalized() ListFilter {
	if f.Limit <= 0 {
		f.Limit = DefaultPageSize
	}
	if f.Limit > MaxPageSize {
		f.Limit = MaxPageSize
	}
	if f.Offset < 0 {
		f.Offset = 0
	}
	return f
}

// DeviceNoteRepository menyimpan relasi antara perangkat (device ID) dan catatan yang pernah dibuat atau dibuka.
type DeviceNoteRepository interface {
	// Touch mencatat bahwa perangkat membuka catatan. Role EDIT tidak pernah diturunkan menjadi VIEW.
	Touch(ctx context.Context, deviceID, noteID string, role AccessMode) error
	// List mengembalikan catatan perangkat yang belum kedaluwarsa, terbaru dibuka lebih dulu, beserta total.
	List(ctx context.Context, deviceID string, f ListFilter) ([]DeviceNoteItem, int, error)
	// Remove melepas catatan dari daftar perangkat (catatannya sendiri tidak dihapus). ErrNotInList bila tidak ada.
	Remove(ctx context.Context, deviceID, noteID string) error

	// NoteTags mengembalikan tag sebuah catatan milik perangkat (kosong bila tidak ada).
	NoteTags(ctx context.Context, deviceID, noteID string) ([]string, error)
	// AddTag idempoten. ErrNotInList bila catatan tidak ada di daftar perangkat.
	AddTag(ctx context.Context, deviceID, noteID, tag string) error
	// RemoveTag idempoten. ErrNotInList bila catatan tidak ada di daftar perangkat.
	RemoveTag(ctx context.Context, deviceID, noteID, tag string) error
	ListTags(ctx context.Context, deviceID string) ([]TagCount, error)
}
