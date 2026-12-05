# Notely

Notely adalah notepad kolaboratif real-time tanpa registrasi. Buka tautan, langsung menulis, dan bagikan
ke orang lain — perubahan tersinkron lewat WebSocket dan dipersist ke MySQL.

## Fitur

- Catatan baru dibuat sekali klik tanpa akun (`/new`); URL edit (`/e/:slug`) dan URL baca (`/v/:slug`) terpisah
- Halaman awal (`/`) menampilkan daftar catatan yang pernah dibuat atau dibuka di perangkat ini, dikenali lewat kode perangkat anonim (UUID di browser), tanpa login. Perangkat yang belum punya catatan sama sekali langsung dibawa ke `/new` pada kunjungan pertama, jadi alur satu klik untuk pengguna baru tetap berlaku. Setiap catatan bisa diberi tag (maks. 10, per perangkat) dan daftar bisa difilter per tag
- Pencarian judul dan isi catatan di daftar perangkat (tanpa membedakan huruf besar/kecil, termasuk sebagian kata), dengan cuplikan dan penanda kata yang cocok. Isi catatan berpassword tidak ikut dicari
- Kode perangkat bisa disalin atau dipindai lewat kode QR, lalu dipakai di browser lain untuk membuka daftar yang sama. Kode dan QR disamarkan sampai Anda menampilkannya
- Sinkronisasi real-time antar-tab dan antar-pengguna (WebSocket, broadcast per room)
- Indikator pengguna aktif, status simpan (Menyimpan / Tersimpan / Offline), auto-reconnect
- Mode hanya-baca lewat tautan view; edit memerlukan tautan edit
- Password opsional dan masa kedaluwarsa (dialog Bagikan menawarkan 1 jam, 24 jam, 7 hari, atau 30 hari; API menerima jumlah jam positif berapa pun), pembersihan otomatis tiap 15 menit
- Debounce 2 detik untuk flush ke MySQL + optimistic versioning di level database
- Frontend responsif (mobile & desktop) dengan Tailwind CSS
- Editor dengan pratinjau: Markdown (heading, list, daftar centang, tabel, kode, tautan), JSON (pretty-print), CSV/TSV (tabel), dan teks/kode (nomor baris). Format dideteksi dari ekstensi judul atau isi catatan
- Editor CodeMirror 6 dengan syntax highlight (Markdown, JSON, JS/TS, Python, Go, Rust, Java, SQL, CSS, HTML, XML, YAML, shell, TOML, INI), nomor baris, undo/redo, dan baris otomatis terlipat
- Toolbar format Markdown (tebal, miring, kode, tautan, judul, daftar, daftar centang, kutipan, blok kode) dengan pintasan `Ctrl/⌘+B`, `I`, `E`, `K`. Tombol Buka file dan Unduh ada di toolbar
- Tema terang, gelap, atau ikut sistem (tombol "Tema" di semua halaman, pilihan disimpan di browser, tanpa kedipan saat dimuat)
- Impor file teks lokal (`.md`, `.txt`, `.json`, `.csv`, `.yml`, kode, dst.) ke catatan dan unduh isi catatan sebagai file
- Batas ukuran (judul 255 karakter, isi 1 MiB), rate limit pembuatan catatan dan verifikasi password, pengecekan Origin WebSocket, dan log JSON terstruktur
- Migrasi skema otomatis saat backend start (golang-migrate). Backend menunggu MySQL siap (30 percobaan, jeda 2 detik) alih-alih langsung berhenti saat boot pertama
- CI GitHub Actions menjalankan format, vet, test unit dan integrasi, build, serta E2E Playwright terhadap stack penuh (nginx + backend + MySQL)

Rencana pengembangan dan progres per phase ada di [docs/ROADMAP_PROGRESS.md](docs/ROADMAP_PROGRESS.md).

## Arsitektur

```
Browser (React + TS + Tailwind)
   │  REST /api/v1/notes, /api/v1/devices/me/*  (+ header X-Device-ID)  +  WS /ws/notes/:slug
   ▼
Go Fiber API (nginx di frontend container mem-proxy /api dan /ws)
   ├── usecase  →  domain  ←  repository (MySQL)
   └── ws hub/room (state di RAM, flush async ke MySQL)
```

## Struktur

```
backend/
  cmd/api/main.go              # entrypoint, config env, graceful shutdown
  cmd/api/retry.go             # ulang koneksi MySQL saat start
  internal/domain/             # entity Note, AccessMode, device/tag/pencarian, error domain
  internal/usecase/            # logika bisnis (catatan: create, get, verify, save, settings; perangkat: daftar, tag, cari)
  internal/repository/mysql/   # implementasi NoteRepository dan DeviceNoteRepository
  internal/delivery/http/      # Fiber: app.go (middleware, rate limit), note_handler.go (catatan + endpoint WebSocket), device_handler.go
  internal/delivery/ws/        # Hub & Room (state catatan di RAM, flush ke MySQL)
  internal/worker/             # cleanup catatan kedaluwarsa
  internal/testutil/           # fake repository untuk test
  pkg/slug/                    # generator slug acak
  pkg/wstoken/                 # token HMAC WebSocket
  migrations/                  # skema MySQL (*.up.sql / *.down.sql, di-embed ke binary)
frontend/
  src/api/client.ts            # klien REST (menyertakan X-Device-ID)
  src/hooks/useCollabNote.ts   # koneksi WS, debounce, reconnect
  src/hooks/useTheme.ts        # store tema (sistem/terang/gelap)
  src/hooks/useDebounced.ts    # debounce nilai (pencarian)
  src/components/              # Editor, CodeEditor, EditorToolbar, NoteList, DeviceSettingsModal, QrCode, ThemeToggle, ShareModal, PasswordGate
  src/lib/                     # deteksi format, perintah Markdown, bahasa editor, batas ukuran, tema, kode perangkat, tag, pencarian
  src/pages/                   # Home (daftar), NewNote (/new), Editor, Viewer, 404
  src/types/                   # tipe Note, WSMessage, DeviceNoteItem
  src/test/setup.ts            # stub untuk Vitest (jsdom)
  e2e/                         # tes E2E Playwright (dijalankan terhadap stack penuh)
  playwright.config.ts
  Dockerfile, nginx.conf       # build statis + proxy /api dan /ws ke backend
backend/Dockerfile
docs/                          # kontrak API, skema database, arsitektur, progres roadmap
.github/workflows/ci.yml       # CI
docker-compose.yml
.env.example
```

## Menjalankan dengan Docker

```bash
cp .env.example .env     # opsional; tanpa .env dipakai nilai default pengembangan
docker compose up --build -d
```

- Aplikasi: http://localhost:3000
- API langsung: http://127.0.0.1:8080/api/v1/notes (hanya dari mesin lokal)
- MySQL tidak dipublikasikan ke host. Akses: `docker compose exec db mysql -p`

Skema dibuat otomatis oleh backend saat start. Volume MySQL lama (dibuat sebelum golang-migrate) tetap
kompatibel karena migrasi pertama memakai `CREATE TABLE IF NOT EXISTS`.

Bila MySQL belum siap saat backend start (mis. boot pertama dengan volume kosong), backend mencoba lagi hingga 30 kali
dengan jeda 2 detik sebelum menyerah. Hanya koneksi yang diulang. Kegagalan migrasi langsung menghentikan backend.

### Catatan upgrade dari versi sebelum Phase 0

- Port MySQL 3306 tidak dipublikasikan lagi, jadi tool seperti DBeaver di `localhost:3306` tidak tersambung. Gunakan `docker compose exec db mysql -p`.
- Port backend 8080 hanya terikat ke `127.0.0.1`.
- WebSocket menolak `Origin` yang host-nya berbeda dari `Host`. Di belakang proxy yang mengubah `Host`, isi `ALLOWED_ORIGINS` dengan origin publik (mis. `https://notely.example`).
- `PROXY_HEADER=X-Real-IP` hanya aman bila backend tidak bisa dijangkau langsung dari internet. Jangan menyalinnya ke deployment lain tanpa memeriksa hal itu.
- Tanpa `ALLOWED_ORIGINS`, API tidak lagi mengirim header CORS. Frontend di origin lain akan diblokir browser.
- `PATCH .../settings` tidak lagi menghapus password atau kedaluwarsa bila field-nya tidak dikirim.

## Menjalankan secara lokal (tanpa Docker)

Butuh MySQL 8.0.19+ (pencatatan perangkat memakai sintaks alias baris `INSERT ... AS new`), Go 1.26+, dan Node 22+.

```bash
# 1. Database kosong (tabel dibuat backend lewat migrasi saat start)
mysql -u root -p -e "CREATE DATABASE notepad_db CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;"

# 2. Backend
cd backend
export MYSQL_DSN="root:secret@tcp(127.0.0.1:3306)/notepad_db?parseTime=true"
go run ./cmd/api        # http://localhost:8080

# 3. Frontend
cd frontend
npm install
npm run dev             # http://localhost:5173 (proxy /api dan /ws ke :8080)
```

## Test

```bash
# Backend (format, vet, unit + race detector)
cd backend
gofmt -l .              # harus kosong
go vet ./...
go test -race ./...

# Test integrasi repository dan migrasi butuh MySQL; tanpa variabel ini test tersebut dilewati.
# DSN harus punya hak CREATE/DROP DATABASE (test membuat database sementara).
TEST_MYSQL_DSN="root:secret@tcp(127.0.0.1:3306)/?parseTime=true" go test -race ./internal/repository/...

# Frontend
cd frontend
npm run typecheck
npm test
```

`go test -race` butuh CGO dan compiler C (gcc). Di Windows pasang MinGW-w64/MSYS2.

Test frontend memakai Vitest. Test komponen dan hook memakai jsdom + Testing Library lewat komentar
`// @vitest-environment jsdom` di baris pertama file test; test logika murni berjalan di Node. `src/test/setup.ts`
menyediakan stub ukuran teks yang dibutuhkan CodeMirror di jsdom. Vitest hanya menjalankan `src/**/*.test.{ts,tsx}`,
sedangkan `e2e/*.spec.ts` dijalankan Playwright.

### E2E (Playwright)

Tes di `frontend/e2e/` menjalankan browser sungguhan terhadap stack penuh: membuat dan menyimpan catatan, toolbar dan
pintasan, daftar, pencarian, tag, kolaborasi dua browser, kode perangkat (termasuk QR), catatan berpassword, dan tema.
Semuanya berasal dari satu IP, jadi longgarkan batas rate saat menjalankan stack:

```bash
CREATE_RATE_LIMIT=1000 API_RATE_LIMIT=1000 docker compose up --build -d
cd frontend
npm run e2e                  # memakai Google Chrome yang terpasang (tanpa mengunduh browser)
```

- Alamat bawaan `http://localhost:3000`; ubah dengan `E2E_BASE_URL`.
- Browser: `E2E_CHANNEL=msedge` untuk Edge, atau `E2E_CHANNEL=` (kosong) untuk Chromium bawaan Playwright
  (`npx playwright install chromium`). Di CI selalu Chromium bawaan.
- Setiap tes memakai kode perangkat sendiri, jadi daftar antar-tes tidak saling mengganggu.
- Hasil gagal (trace dan screenshot) ada di `frontend/test-results/` dan diunggah sebagai artefak oleh CI.

## Migrasi database

File SQL di `backend/migrations/` bernama `NNNNNN_nama.up.sql` dan `NNNNNN_nama.down.sql`. Backend menjalankan semua
migrasi `up` yang belum diterapkan saat start; status disimpan di tabel `schema_migrations`. Satu file
sebaiknya berisi satu statement. Detail skema: [docs/DATABASE.md](docs/DATABASE.md).

## API

| Method | Path | Deskripsi |
| --- | --- | --- |
| POST | `/api/v1/notes` | Buat catatan baru |
| GET | `/api/v1/notes/:slug` | Ambil metadata catatan (konten disembunyikan jika berpassword) |
| POST | `/api/v1/notes/:slug/verify` | Verifikasi password |
| PUT | `/api/v1/notes/:edit_slug` | Simpan konten (optimistic versioning) |
| PATCH | `/api/v1/notes/:edit_slug/settings` | Atur password (`password: ""` untuk menghapus) dan `ttl_hours` (`0` untuk menghapus). Field yang tidak dikirim tidak diubah |
| GET | `/api/v1/devices/me/notes` | Daftar catatan perangkat (`limit`, `offset`, `tag`, `q`). Butuh header `X-Device-ID` |
| DELETE | `/api/v1/devices/me/notes/:note_id` | Lepas catatan dari daftar perangkat (catatannya tidak dihapus) |
| POST | `/api/v1/devices/me/notes/:note_id/tags` | Tambah tag (`{"tag": "kerja"}`) |
| DELETE | `/api/v1/devices/me/notes/:note_id/tags/:tag` | Hapus tag |
| GET | `/api/v1/devices/me/tags` | Daftar tag perangkat beserta jumlah catatan |
| GET | `/health` | Health check |
| WS | `/ws/notes/:slug` | Sinkronisasi real-time |

Pesan WebSocket: klien kirim `CONTENT_UPDATE`; server mengirim `INIT_STATE`,
`CONTENT_BROADCAST`, `PRESENCE_UPDATE`, dan `SYNC_SAVED`. Koneksi yang tidak mengirim pesan selama 60 detik ditutup server
dan frontend menyambung ulang otomatis.

Kontrak lengkap (request, response, status code, batas): [docs/API.md](docs/API.md).

## Variabel lingkungan

| Nama | Default | Keterangan |
| --- | --- | --- |
| `MYSQL_DSN` | `root:secret@tcp(127.0.0.1:3306)/notepad_db?parseTime=true` | DSN MySQL. Di Docker Compose dirakit dari `MYSQL_ROOT_PASSWORD` dan `MYSQL_DATABASE` (tidak dibaca langsung dari `.env`) |
| `PORT` | `8080` | Port HTTP backend. Di Docker Compose tetap `8080` |
| `ALLOWED_ORIGINS` | kosong | Origin tambahan yang boleh membuka WebSocket (pisah koma, `*` = semua). Kosong = hanya Origin dengan host sama dengan request |
| `PROXY_HEADER` | kosong | Header IP klien dari reverse proxy tepercaya (mis. `X-Real-IP`) untuk rate limit. Kosong = IP koneksi. Jangan diisi bila backend bisa dijangkau langsung dari internet. Di Docker Compose nilainya tetap `X-Real-IP` (diatur di `docker-compose.yml`, bukan dari `.env`) |
| `CREATE_RATE_LIMIT` | `10` | Batas `POST /api/v1/notes` per IP per menit. Naikkan bila banyak pengguna berbagi satu IP. Kosong, `0`, atau nilai tidak valid memakai default (`0` bukan "tanpa batas") |
| `API_RATE_LIMIT` | `60` | Batas semua permintaan `/api/v1/notes/*` per IP per menit. Naikkan untuk E2E atau pengguna yang berbagi IP. Aturan nilai sama dengan `CREATE_RATE_LIMIT` |
| `MYSQL_ROOT_PASSWORD`, `MYSQL_DATABASE` | `secret`, `notepad_db` | Hanya dipakai `docker-compose.yml` (lewat `.env`) |
| `TEST_MYSQL_DSN` | kosong | Hanya untuk test integrasi, lihat bagian Test |
| `E2E_BASE_URL`, `E2E_CHANNEL` | `http://localhost:3000`, `chrome` (lokal) | Hanya untuk E2E Playwright, lihat bagian E2E |
| `WS_TOKEN_SECRET` | acak per proses | Kunci HMAC untuk token WebSocket catatan berpassword. Set nilai tetap bila backend dijalankan lebih dari satu replika. **Di Docker Compose** bila tidak diisi dipakai nilai tetap `dev-only-ganti-di-produksi` (bukan acak), jadi wajib diganti di `.env` untuk produksi |

## Catatan keamanan

Slug panjang (12 karakter acak base62) berfungsi sebagai bearer token. Password disimpan
sebagai hash bcrypt. Catatan berpassword tidak membocorkan isi lewat HTTP maupun WebSocket:
klien harus menukar password lewat `POST /api/v1/notes/:slug/verify` dan menyertakan
`ws_token` (HMAC, berlaku 10 menit, terikat ke id catatan) di query WebSocket
`/ws/notes/:slug?token=...`. Tanpa token valid koneksi ditutup (kode 1008).

Batas perlindungan password: password melindungi pembacaan isi dan sinkronisasi WebSocket. `PUT /api/v1/notes/:edit_slug`
dan `PATCH /api/v1/notes/:edit_slug/settings` hanya memeriksa bahwa slug adalah `edit_slug`, tidak memeriksa password,
sehingga pemegang `edit_slug` bisa menimpa isi serta mengganti atau menghapus password. Judul catatan berpassword juga tetap
terlihat lewat `GET /api/v1/notes/:slug`.

Perlindungan penyalahgunaan:

- Judul maksimum 255 karakter dan isi maksimum 1 MiB. Melewati batas: HTTP `413`, WebSocket ditutup dengan kode 1009.
- `POST /api/v1/notes`: 10 permintaan/menit per IP (`CREATE_RATE_LIMIT`). `POST /api/v1/notes/:slug/verify`: 10 permintaan/menit per IP dan slug. Semua `/api/v1/notes/*`: 60 permintaan/menit per IP (`API_RATE_LIMIT`). `/api/v1/devices/me/*`: 120 permintaan/menit per IP. Selebihnya `429` dengan header `Retry-After`.
- Tanpa header CORS secara default (frontend same-origin). Origin lain harus didaftarkan di `ALLOWED_ORIGINS`.
- Koneksi WebSocket dengan header `Origin` asing ditolak (`403`). Klien tanpa `Origin` (non-browser) tetap diterima.
- Pesan error internal (mis. kesalahan database) tidak dikirim ke klien. Log JSON tidak memuat query string, jadi `ws_token` tidak tercatat.

Kode perangkat (Device ID):

- Kode perangkat adalah UUID acak yang dibuat dan disimpan di `localStorage` browser, lalu dikirim lewat header `X-Device-ID`. Server memakainya hanya untuk mencatat catatan mana yang pernah dibuat atau dibuka perangkat itu.
- **Kode perangkat bukan autentikasi.** Siapa pun yang tahu kodenya bisa membaca daftar catatan perangkat tersebut, termasuk `edit_slug` untuk catatan yang pernah diedit. Perlakukan seperti tautan edit: jangan dibagikan.
- Menghapus data browser membuat kode baru dan daftar lama tidak terlihat lagi. Simpan kodenya (tombol "Perangkat") atau pakai di browser lain lewat fitur impor.
- Catatan berpassword baru masuk daftar setelah password terverifikasi. Pencarian hanya mencocokkan judul catatan berpassword, tidak isinya, dan tidak menampilkan cuplikan.
- Melepas catatan dari daftar tidak menghapus catatan itu. Catatan yang kedaluwarsa hilang dari daftar dan dihapus bersama relasinya oleh worker.
- Permintaan dengan header `X-Device-ID` yang tidak valid diperlakukan seperti tanpa header pada endpoint catatan, dan ditolak `400` pada endpoint `/devices/me`.

State WebSocket hidup di RAM satu instance backend — untuk skala lebih dari satu instance
diperlukan pub/sub (mis. Redis) atau sticky session, dan `WS_TOKEN_SECRET` harus sama di
semua replika.
