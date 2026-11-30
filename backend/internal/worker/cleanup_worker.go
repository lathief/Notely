package worker

import (
	"context"
	"log"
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
				log.Printf("[Cleanup] gagal menghapus catatan kedaluwarsa: %v", err)
			} else if deleted > 0 {
				log.Printf("[Cleanup] menghapus %d catatan kedaluwarsa", deleted)
			}
		}
	}
}
