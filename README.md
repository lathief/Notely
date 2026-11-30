# Notely

Notely adalah notepad kolaboratif real-time tanpa registrasi. Buka tautan, langsung menulis, dan bagikan
ke orang lain — perubahan tersinkron lewat WebSocket dan dipersist ke MySQL.

## Fitur

- Catatan baru dibuat sekali klik tanpa akun; URL edit (`/e/:slug`) dan URL baca (`/v/:slug`) terpisah
- Sinkronisasi real-time antar-tab dan antar-pengguna (WebSocket, broadcast per room)
- Indikator pengguna aktif, status simpan (Menyimpan / Tersimpan / Offline), auto-reconnect
- Mode hanya-baca lewat tautan view; edit memerlukan tautan edit
- Password opsional dan masa kedaluwarsa (1 jam - 30 hari), pembersihan otomatis tiap 15 menit
- Debounce 2 detik untuk flush ke MySQL + optimistic versioning di level database
- Frontend responsif (mobile & desktop) dengan Tailwind CSS
- Editor dengan pratinjau: Markdown (heading, list, tabel, kode, tautan), JSON (pretty-print), CSV/TSV (tabel), dan teks/kode (nomor baris). Format dideteksi dari ekstensi judul atau isi catatan
- Impor file teks lokal (`.md`, `.txt`, `.json`, `.csv`, `.yml`, kode, dst.) ke catatan dan unduh isi catatan sebagai file

## Arsitektur

```
Browser (React + TS + Tailwind)
   │  REST /api/v1/notes  +  WS /ws/notes/:slug
   ▼
Go Fiber API (nginx di frontend container mem-proxy /api dan /ws)
   ├── usecase  →  domain  ←  repository (MySQL)
   └── ws hub/room (state di RAM, flush async ke MySQL)
```

## Struktur

```
backend/
  cmd/api/main.go              # entrypoint, config, graceful shutdown
  internal/domain/             # entity Note, AccessMode, error domain
  internal/usecase/            # logika bisnis (create, get, verify, save, settings)
  internal/repository/mysql/   # implementasi NoteRepository
  internal/delivery/http/      # Fiber handler & route
  internal/delivery/ws/        # Hub & Room WebSocket
  internal/worker/             # cleanup catatan kedaluwarsa
  pkg/slug/                    # generator slug acak
  migrations/                  # skema MySQL
frontend/
  src/hooks/useCollabNote.ts   # koneksi WS, debounce, reconnect
  src/components/              # Editor, ShareModal, PasswordGate
  src/pages/                   # Home, Editor, Viewer, 404
docker-compose.yml
```

## Menjalankan dengan Docker

```bash
docker compose up --build -d
```

- Aplikasi: http://localhost:3000
- API langsung: http://localhost:8080/api/v1/notes
- MySQL: localhost:3306 (`root` / `secret`, database `notepad_db`)

## Menjalankan secara lokal (tanpa Docker)

Butuh MySQL 8 dan Go 1.24+, Node 22+.

```bash
# 1. Database
mysql -u root -p -e "CREATE DATABASE notepad_db CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;"
mysql -u root -p notepad_db < backend/migrations/000001_create_notes_table.up.sql

# 2. Backend
cd backend
export MYSQL_DSN="root:secret@tcp(127.0.0.1:3306)/notepad_db?parseTime=true"
go run ./cmd/api        # http://localhost:8080

# 3. Frontend
cd frontend
npm install
npm run dev             # http://localhost:5173 (proxy /api dan /ws ke :8080)
```

## API

| Method | Path | Deskripsi |
| --- | --- | --- |
| POST | `/api/v1/notes` | Buat catatan baru |
| GET | `/api/v1/notes/:slug` | Ambil metadata catatan (konten disembunyikan jika berpassword) |
| POST | `/api/v1/notes/:slug/verify` | Verifikasi password |
| PUT | `/api/v1/notes/:edit_slug` | Simpan konten (optimistic versioning) |
| PATCH | `/api/v1/notes/:edit_slug/settings` | Atur password (`password: ""` untuk menghapus) dan `ttl_hours` |
| GET | `/health` | Health check |
| WS | `/ws/notes/:slug` | Sinkronisasi real-time |

Pesan WebSocket: klien kirim `CONTENT_UPDATE`; server mengirim `INIT_STATE`,
`CONTENT_BROADCAST`, `PRESENCE_UPDATE`, dan `SYNC_SAVED`.

## Variabel lingkungan

| Nama | Default | Keterangan |
| --- | --- | --- |
| `MYSQL_DSN` | `root:secret@tcp(127.0.0.1:3306)/notepad_db?parseTime=true` | DSN MySQL |
| `PORT` | `8080` | Port HTTP backend |
| `WS_TOKEN_SECRET` | acak per proses | Kunci HMAC untuk token WebSocket catatan berpassword. Set nilai tetap bila backend dijalankan lebih dari satu replika |

## Catatan keamanan

Slug panjang (12 karakter acak base62) berfungsi sebagai bearer token. Password disimpan
sebagai hash bcrypt. Catatan berpassword tidak membocorkan isi lewat HTTP maupun WebSocket:
klien harus menukar password lewat `POST /api/v1/notes/:slug/verify` dan menyertakan
`ws_token` (HMAC, berlaku 10 menit, terikat ke id catatan) di query WebSocket
`/ws/notes/:slug?token=...`. Tanpa token valid koneksi ditutup (kode 1008).

State WebSocket hidup di RAM satu instance backend — untuk skala lebih dari satu instance
diperlukan pub/sub (mis. Redis) atau sticky session, dan `WS_TOKEN_SECRET` harus sama di
semua replika.
