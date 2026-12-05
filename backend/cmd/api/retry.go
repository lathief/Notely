package main

import (
	"log/slog"
	"time"
)

// retry menjalankan fn hingga berhasil atau attempts habis, dengan jeda delay di antara percobaan.
// Dipakai untuk menunggu MySQL siap saat boot pertama (healthcheck bisa lulus saat server inisialisasi
// sementara masih berjalan, lalu MySQL restart sebentar).
func retry(attempts int, delay time.Duration, sleep func(time.Duration), fn func() error) error {
	var err error
	for i := 1; i <= attempts; i++ {
		if err = fn(); err == nil {
			return nil
		}
		slog.Warn("percobaan gagal, mengulang", "attempt", i, "of", attempts, "err", err)
		if i < attempts {
			sleep(delay)
		}
	}
	return err
}
