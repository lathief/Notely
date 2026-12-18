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
			deleteCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
			deleted, err := repo.DeleteExpired(deleteCtx)
			cancel()
			if err != nil {
				slog.Error("gagal menghapus catatan kedaluwarsa", "err", err)
			} else if deleted > 0 {
				slog.Info("menghapus catatan kedaluwarsa", "count", deleted)
			}
		}
	}
}
