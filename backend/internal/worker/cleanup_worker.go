package worker

import (
	"context"
	"log/slog"
	"time"

	"notely/internal/domain"
)

// StartCleanupWorker menghapus catatan kedaluwarsa secara berkala
func StartCleanupWorker(ctx context.Context, repo domain.NoteRepository, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if deleted, err := repo.DeleteExpired(context.Background()); err != nil {
				slog.Error("gagal menghapus catatan kedaluwarsa", "err", err)
			} else if deleted > 0 {
				slog.Info("menghapus catatan kedaluwarsa", "count", deleted)
			}
		}
	}
}
