package worker

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"notely/internal/domain"
	"notely/internal/testutil"
)

type countingRepo struct {
	*testutil.MemRepo
	calls atomic.Int32
}

func (c *countingRepo) DeleteExpired(ctx context.Context) (int64, error) {
	c.calls.Add(1)
	return c.MemRepo.DeleteExpired(ctx)
}

func TestStartCleanupWorker_RunsAndStopsOnCancel(t *testing.T) {
	repo := &countingRepo{MemRepo: testutil.NewMemRepo()}
	past := time.Now().Add(-time.Minute)
	_ = repo.Create(context.Background(), &domain.Note{ID: "exp-1", EditSlug: "e1", ViewSlug: "v1", ExpiresAt: &past})

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		StartCleanupWorker(ctx, repo, 15*time.Millisecond)
	}()

	deadline := time.Now().Add(time.Second)
	for repo.calls.Load() == 0 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	cancel()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("worker tidak berhenti setelah context dibatalkan")
	}
	if repo.ByID("exp-1") != nil {
		t.Fatal("catatan kedaluwarsa seharusnya sudah dihapus oleh worker")
	}
}
