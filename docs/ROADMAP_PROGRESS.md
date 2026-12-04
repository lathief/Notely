# Progres Roadmap

Tujuan: proyek pribadi/portofolio dengan CRDT (Yjs), riwayat versi, offline, daftar catatan berbasis device ID, export, dan editor kaya.
Setiap phase dikerjakan di branch sendiri dan di-merge lewat Pull Request.

| Phase | Branch | Task | Status |
| --- | --- | --- | --- |
| 0 Fondasi | `feat/phase-0-foundation` | 1 Test dan CI, 2 Migrasi, 3 Hardening | Selesai, menunggu review PR |
| 1 Editor dan tema | `feat/phase-1-editor-theme` | 4 Tema gelap, 5 CodeMirror 6, 6 Toolbar | Belum |
| 2 Device, daftar, pencarian | `feat/phase-2-device-notes-search` | 7 Device ID, 8 Daftar, 9 Tag, 10 Pencarian, 11 Ekspor/impor device ID | Belum |
| 3 CRDT | `feat/phase-3-crdt-yjs` | 12 Relay Yjs, 13 Binding frontend, 14 Awareness, 15 Kompaksi | Belum |
| 4 Riwayat versi | `feat/phase-4-version-history` | 16 Snapshot dan API, 17 UI dan restore | Belum |
| 5 Offline | `feat/phase-5-offline-pwa` | 18 y-indexeddb, 19 PWA | Belum |
| 6 Export dan final | `feat/phase-6-export-finalization` | 20 Export HTML/PDF, 21 Finalisasi | Belum |

## Phase 0

### Task 1: Test dan CI
- Test unit: `pkg/slug`, `pkg/wstoken`, `usecase` (dengan `testutil.MemRepo`), `lib/noteFormat` (Vitest).
- Workflow `.github/workflows/ci.yml`: gofmt, `go vet`, `go test -race` (dengan MySQL 8), typecheck, `npm test`, `npm run build`, `docker compose build`.
- `.gitattributes` memaksa LF untuk `*.go` agar `gofmt -l` bersih di Windows (`core.autocrlf=true`).
- Testing Library belum ditambahkan karena belum ada test komponen. Ditambahkan di Task 4.

### Task 2: Migrasi golang-migrate
- Migrasi di-embed ke binary dan dijalankan saat start. Ditambahkan `000001_create_notes_table.down.sql`.
- Mount `docker-entrypoint-initdb.d` dihapus. Port 3306 tidak lagi dipublikasikan. Kredensial dari `.env` (default dipertahankan agar `docker compose up` tetap jalan tanpa `.env`).
- Diuji: up, up ulang (idempoten), down, dan up di database lama tanpa `schema_migrations`. Diverifikasi juga lewat `docker compose up` pada volume kosong: tabel `notes` dan `schema_migrations` terbentuk.

### Task 3: Hardening
- Batas judul 255 karakter dan isi 1 MiB di satu tempat (`domain.ValidateNoteInput`). `413` untuk HTTP, close 1009 untuk WebSocket.
- Rate limit pembuatan dan verifikasi password. Limiter lama (60/menit) di Docker sebelumnya memakai IP kontainer nginx sehingga dipakai bersama semua pengguna. Sekarang memakai `X-Real-IP` lewat `PROXY_HEADER`, dan port backend di host hanya di loopback agar header tidak bisa dipalsukan dari luar.
- Pengecekan Origin WebSocket. nginx kini meneruskan `Host $http_host` (dengan port) di `/ws/`.
- Log JSON dengan `slog`, pesan error 500 tidak lagi membocorkan detail.
- Perbaikan data race yang sudah ada: goroutine penulis WebSocket memakai `Conn` yang sudah dikembalikan ke pool setelah handler return. Handler kini menunggu goroutine itu selesai, dan penulisan diberi deadline 10 detik.

### Hasil verifikasi
- `gofmt -l .` kosong, `go vet ./...` bersih, `go test -race ./...` lolos (termasuk test integrasi MySQL dengan MySQL 8.0 di Docker).
- `npm run typecheck` dan `npm test` lolos.
- Stack Docker: create catatan lewat nginx, `429` setelah 10 permintaan, WebSocket dengan Origin asing `403`, log JSON.

### Catatan untuk phase berikutnya
- Frontend belum menangani `413`/`429` dengan pesan khusus, dan impor file di atas 1 MiB akan membuat koneksi WS ditutup lalu tersambung ulang tanpa menyimpan perubahan itu.
- `PATCH .../settings` tanpa `password` menghapus password yang ada (perilaku lama, belum diubah).
- Batas CORS masih `*` (tanpa kredensial).
- Penjelasan batasan Device ID (bukan autentikasi) ditambahkan di Phase 2 saat fiturnya ada.
