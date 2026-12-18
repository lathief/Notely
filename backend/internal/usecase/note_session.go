package usecase

import (
	"context"
	"errors"
	"sync"
	"time"

	"notely/internal/domain"
)

const maxRebaseAttempts = 3

// SessionObserver menghubungkan event penulisan/pengaturan catatan dari HTTP ke sesi WebSocket aktif
// tanpa membuat lapisan usecase bergantung pada paket delivery/ws.
type SessionObserver interface {
	OnExternalSave(noteID, title, content string, version uint)
	OnSettingsChanged(noteID string, passwordChanged bool, expiresAt *time.Time)
}

// NoteSessionService menyatukan koordinasi versi antara penulisan HTTP PUT dan flush sesi WebSocket.
type NoteSessionService struct {
	uc       *NoteUsecase
	mu       sync.RWMutex
	observer SessionObserver
}

func NewNoteSessionService(uc *NoteUsecase) *NoteSessionService {
	return &NoteSessionService{uc: uc}
}

func (s *NoteSessionService) SetObserver(obs SessionObserver) {
	s.mu.Lock()
	s.observer = obs
	s.mu.Unlock()
}

func (s *NoteSessionService) getObserver() SessionObserver {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.observer
}

// SaveWithRebase menyimpan konten dari sesi real-time. Bila terjadi konflik versi optimistic lock,
// layanan memuat ulang versi terbaru dari repository dan mengulang penyimpanan (LWW pada versi terkini)
// agar ketikan aktif tidak hilang permanen.
func (s *NoteSessionService) SaveWithRebase(ctx context.Context, noteID, title, content string, expectedVersion uint) (uint, error) {
	ver := expectedVersion
	var lastErr error
	for attempt := 0; attempt < maxRebaseAttempts; attempt++ {
		newVer, err := s.uc.SaveContent(ctx, noteID, title, content, ver)
		if err == nil {
			return newVer, nil
		}
		if !errors.Is(err, domain.ErrVersionConflict) {
			return 0, err
		}
		lastErr = err
		fresh, getErr := s.uc.GetByID(ctx, noteID)
		if getErr != nil {
			return 0, getErr
		}
		ver = fresh.Version
	}
	return 0, lastErr
}

// SaveFromHTTP menyimpan konten melalui REST PUT dengan optimistic locking ketat, lalu menyinkronkan
// room WebSocket aktif (jika ada) agar versi di RAM tidak menyimpang dari database.
func (s *NoteSessionService) SaveFromHTTP(ctx context.Context, noteID, title, content string, expectedVersion uint) (uint, error) {
	newVer, err := s.uc.SaveContent(ctx, noteID, title, content, expectedVersion)
	if err != nil {
		return 0, err
	}
	if obs := s.getObserver(); obs != nil {
		savedTitle := title
		if savedTitle == "" {
			savedTitle = "Untitled Note"
		}
		obs.OnExternalSave(noteID, savedTitle, content, newVer)
	}
	return newVer, nil
}

// NotifySettingsChanged memberi tahu room WebSocket aktif ketika password atau expires_at berubah.
func (s *NoteSessionService) NotifySettingsChanged(noteID string, passwordChanged bool, expiresAt *time.Time) {
	if obs := s.getObserver(); obs != nil {
		obs.OnSettingsChanged(noteID, passwordChanged, expiresAt)
	}
}
