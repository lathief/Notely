package usecase

import (
	"context"
	"time"

	"notely/internal/domain"
	"notely/pkg/slug"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type NoteUsecase struct {
	repo domain.NoteRepository
}

func NewNoteUsecase(repo domain.NoteRepository) *NoteUsecase {
	return &NoteUsecase{repo: repo}
}

func (u *NoteUsecase) CreateNote(ctx context.Context) (*domain.Note, error) {
	editSlug, err := slug.Generate(12)
	if err != nil {
		return nil, err
	}
	viewSlug, err := slug.Generate(12)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	note := &domain.Note{
		ID:           uuid.NewString(),
		EditSlug:     editSlug,
		ViewSlug:     viewSlug,
		Title:        "Untitled Note",
		Content:      "",
		Version:      1,
		LastEditedAt: now,
		CreatedAt:    now,
		UpdatedAt:    now,
		AccessMode:   domain.AccessModeEdit,
	}

	if err := u.repo.Create(ctx, note); err != nil {
		return nil, err
	}
	return note, nil
}

func (u *NoteUsecase) GetByID(ctx context.Context, id string) (*domain.Note, error) {
	note, err := u.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if note.IsExpired() {
		return nil, domain.ErrNoteExpired
	}
	return note, nil
}

func (u *NoteUsecase) GetBySlug(ctx context.Context, s string) (*domain.Note, error) {
	note, err := u.repo.FindBySlug(ctx, s)
	if err != nil {
		return nil, err
	}
	if note.IsExpired() {
		return nil, domain.ErrNoteExpired
	}
	return note, nil
}

func (u *NoteUsecase) VerifyPassword(ctx context.Context, s, rawPassword string) (bool, error) {
	note, err := u.GetBySlug(ctx, s)
	if err != nil {
		return false, err
	}
	if !note.IsProtected || note.PasswordHash == nil {
		return true, nil
	}
	err = bcrypt.CompareHashAndPassword([]byte(*note.PasswordHash), []byte(rawPassword))
	return err == nil, nil
}

func (u *NoteUsecase) SaveContent(ctx context.Context, id, title, content string, version uint) (uint, error) {
	if err := domain.ValidateNoteInput(title, content); err != nil {
		return 0, err
	}
	if title == "" {
		title = "Untitled Note"
	}
	return u.repo.UpdateContent(ctx, id, title, content, version)
}

func (u *NoteUsecase) UpdateSettings(ctx context.Context, editSlug string, newPassword *string, ttlHours *int) error {
	note, err := u.GetBySlug(ctx, editSlug)
	if err != nil {
		return err
	}
	if note.AccessMode != domain.AccessModeEdit {
		return domain.ErrUnauthorized
	}

	// nil = biarkan nilai lama; password "" atau ttl == 0 = hapus
	hashPtr := note.PasswordHash
	if newPassword != nil {
		hashPtr = nil
		if *newPassword != "" {
			if n := len(*newPassword); n < domain.MinPasswordBytes || n > domain.MaxPasswordBytes {
				return domain.ErrInvalidPasswordLength
			}
			hashed, err := bcrypt.GenerateFromPassword([]byte(*newPassword), bcrypt.DefaultCost)
			if err != nil {
				return err
			}
			h := string(hashed)
			hashPtr = &h
		}
	}

	expPtr := note.ExpiresAt
	if ttlHours != nil {
		if *ttlHours < 0 || *ttlHours > domain.MaxTTLHours {
			return domain.ErrInvalidTTL
		}
		expPtr = nil
		if *ttlHours > 0 {
			exp := time.Now().UTC().Add(time.Duration(*ttlHours) * time.Hour)
			expPtr = &exp
		}
	}

	return u.repo.UpdateSettings(ctx, note.ID, hashPtr, expPtr)
}
