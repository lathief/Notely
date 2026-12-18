# Notely

[![CI](https://github.com/lathief/Notely/actions/workflows/ci.yml/badge.svg)](https://github.com/lathief/Notely/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white)](backend/go.mod)
[![React](https://img.shields.io/badge/React-18%20%2B%20TypeScript-61DAFB?logo=react&logoColor=black)](frontend/package.json)

> **Language:** Bahasa Indonesia · [English summary](README.en.md)

Notely adalah **notepad kolaboratif real-time tanpa registrasi** berbasis **Go (Fiber + WebSocket)**, **MySQL 8**, dan **React + TypeScript + CodeMirror 6**. Buka tautan, tulis, dan bagikan tautan edit (`/e/:slug`) atau baca-saja (`/v/:slug`) dengan proteksi password opsional, kedaluwarsa otomatis, daftar catatan per perangkat, tag, dan pencarian.

---

## Arsitektur Sistem

```mermaid
flowchart LR
  Browser["Browser (React + TS + CodeMirror 6)"] -- "/api/v1/*, /ws/notes/:slug" --> Nginx["Nginx Unprivileged (:8080)<br/>CSP + Security Headers + Query-less Log"]
  Nginx -- "X-Real-IP, Host" --> Fiber["Go Fiber API (Distroless Non-Root :8080)"]
  subgraph Backend["Backend Go (Clean Architecture)"]
    Fiber --> MW["Middleware: slog JSON, CORS, Rate Limit, X-Device-ID, WS Origin"]
    MW --> Handler["delivery/http: NoteHandler, DeviceHandler, WS Upgrade"]
    Handler --> Hub["delivery/ws: Hub & Room (RAM state, 2s debounce flush)"]
    Handler --> UC["usecase: NoteUsecase, DeviceUsecase"]
    Hub --> UC
    UC --> Domain["domain: Entities, Validation, Repository Interfaces"]
    UC --> Repo["repository/mysql: NoteRepo, DeviceNoteRepo"]
    Worker["worker: Cleanup Expired (15m)"] --> Repo
    Migrate["golang-migrate (embedded)"] --> MySQL
  end
  Repo --> MySQL[("MySQL 8.0<br/>(dedicated app user)")]
```

---

## Angka Pembuktian Rekayasa (Terverifikasi)

| Metrik | Nilai Terukur | Keterangan |
| --- | --- | --- |
| Backend Go unit/HTTP/WS tests | **83 fungsi test** | Lulus `go test -race -count=1 ./...` |
| Backend statement coverage (tanpa MySQL) | **59,1%** | `ws` **87,9%** · `worker` **91,7%** · `http` 87,0% · `slug` 92,9% · `wstoken` 89,4% (`mysql` integrasi jalan di CI) |
| Frontend Vitest unit & component tests | **155 test** (22 file) | Lulus `npx tsc --noEmit` & `npx vitest run` |
| Vulnerability scan (`govulncheck` & `npm audit --omit=dev`) | **0 kerentanan** | Terverifikasi pada dependensi produksi Go & npm |
| End-to-End (Playwright) | **7 skenario** | Menjalankan stack penuh (nginx + Go + MySQL) di CI |
| Endpoint API | **12** | 5 REST catatan, 5 REST perangkat, `GET /health`, 1 WebSocket |
| Architecture Decision Records | **3 ADR** | [docs/adr/](docs/adr/) |
| Migrasi SQL | **3 migrasi** (up + down) | Di-embed ke binary, diuji `up → down → up` di CI |

---

## Quick Start (1 Perintah)

```bash
cp .env.example .env          # opsional untuk lokal; wajib isi WS_TOKEN_SECRET di produksi
docker compose up -d --wait   # atau: make up
```

- **Aplikasi Web:** `http://localhost:3000`
- **API langsung (loopback saja):** `http://127.0.0.1:8080/api/v1/notes`
- **MySQL:** tidak dipublikasikan ke host (`docker compose exec db mysql -u notely -p notepad_db`)

### Contoh Request & Response (`curl`)

```bash
# 1. Buat catatan baru
curl -s -X POST http://localhost:3000/api/v1/notes | jq .
# => {"id":"...","edit_slug":"aB3x9Kp2LmNq","view_slug":"zQ7w4Rt8YvCx","title":"Untitled Note","version":1,"access_mode":"EDIT","is_protected":false}

# 2. Pasang password (8-72 byte) & TTL (1-8760 jam)
curl -s -X PATCH http://localhost:3000/api/v1/notes/<edit_slug>/settings \
  -H "Content-Type: application/json" \
  -d '{"password":"kuncirahasia","ttl_hours":24}'
# => {"status":"SETTINGS_UPDATED"}

# 3. Verifikasi password untuk mendapatkan ws_token (HMAC-SHA256, TTL 10 menit)
curl -s -X POST http://localhost:3000/api/v1/notes/<view_slug>/verify \
  -H "Content-Type: application/json" \
  -d '{"password":"kuncirahasia"}'
# => {"note":{...},"ws_token":"<base64>.<hmac>"}
```

---

## Fitur Utama (Saat Ini)

- **Tanpa Login, URL Kapabilitas:** `/new` membuat catatan dalam 1 klik; slug 12 karakter **base62 murni** (`crypto/rand`, rejection sampling) memisahkan tautan edit (`/e/:slug`) dan baca-saja (`/v/:slug`).
- **Sinkronisasi Real-Time & Editor Kaya:** WebSocket per room dengan indikator pengguna aktif, status simpan, debounce 2 detik ke MySQL + *optimistic locking*, editor **CodeMirror 6** (syntax highlight lazy 15+ bahasa), toolbar Markdown + pintasan, pratinjau Markdown/JSON/CSV/kode, impor/ekspor file, dan tema terang/gelap/sistem tanpa kedipan.
- **Daftar Perangkat, Tag & Pencarian:** Kode perangkat anonim (`X-Device-ID`, ekspor/impor + QR SVG), tag per perangkat (batas 10 tag ditegakkan atomik dengan `SELECT ... FOR UPDATE`), serta pencarian judul & isi dengan cuplikan (isi catatan berpassword tidak ikut dicari).
- **Hardening Keamanan & Infrastruktur:**
  - `WS_TOKEN_SECRET` **fail-closed** pada mode non-development (`APP_ENV=production` menolak secret kosong, `< 32` byte, atau nilai contoh).
  - Validasi ketat `ttl_hours` (`0` atau `1..8760` jam), panjang password (`8..72` byte UTF-8), batas judul 255 karakter & isi 1 MiB (`413` / WS `1009`), rate limit per IP dan per IP+slug, serta pemeriksaan Origin WebSocket.
  - Container backend **distroless non-root** (`USER 65532:65532`) + built-in `-healthcheck`; frontend **nginx-unprivileged** dengan CSP ketat, security headers, `client_max_body_size 3m`, dan access log tanpa query string (`ws_token` tidak tercatat).
  - Docker Compose memakai akun MySQL aplikasi khusus (bukan `root`), `read_only: true`, `cap_drop: [ALL]`, `no-new-privileges:true`, dan `condition: service_healthy`.

---

## Ringkasan API

| Method | Path | Deskripsi |
| --- | --- | --- |
| `POST` | `/api/v1/notes` | Buat catatan baru |
| `GET` | `/api/v1/notes/:slug` | Ambil metadata/isi catatan (konten dikosongkan bila berpassword) |
| `POST` | `/api/v1/notes/:slug/verify` | Verifikasi password & terbitkan `ws_token` |
| `PUT` | `/api/v1/notes/:edit_slug` | Simpan konten (*optimistic versioning*) |
| `PATCH` | `/api/v1/notes/:edit_slug/settings` | Atur password (`8..72` byte atau `""` hapus) & `ttl_hours` (`0` atau `1..8760`) |
| `GET` | `/api/v1/devices/me/notes` | Daftar & cari catatan perangkat (`limit`, `offset`, `tag`, `q`) |
| `DELETE` | `/api/v1/devices/me/notes/:note_id` | Lepas catatan dari daftar perangkat |
| `POST` | `/api/v1/devices/me/notes/:note_id/tags` | Tambah tag (maks. 10/catatan, atomik) |
| `DELETE` | `/api/v1/devices/me/notes/:note_id/tags/:tag` | Hapus tag |
| `GET` | `/api/v1/devices/me/tags` | Daftar tag perangkat beserta jumlah catatan |
| `GET` | `/health` | Health check proses backend |
| `WS` | `/ws/notes/:slug` | Sinkronisasi real-time |

Kontrak lengkap: [docs/API.md](docs/API.md) · Skema database: [docs/DATABASE.md](docs/DATABASE.md) · Arsitektur detail: [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) · Kebijakan keamanan: [SECURITY.md](SECURITY.md) · Riwayat rilis: [CHANGELOG.md](CHANGELOG.md).

---

## Menjalankan Lokal & Pengujian

Prasyarat lokal tanpa Docker: MySQL 8.0.19+, Go 1.26+, Node 22+.

```bash
# Backend
cd backend
export MYSQL_DSN="notely:notely_secret@tcp(127.0.0.1:3306)/notepad_db?parseTime=true"
go run ./cmd/api        # http://localhost:8080

# Frontend
cd frontend
npm ci
npm run dev             # http://localhost:5173 (proxy /api dan /ws ke :8080)
```

Menjalankan seluruh pengecekan:

```bash
make lint               # gofmt, go vet, tsc --noEmit
make test               # go test -race -count=1 ./... + vitest run
make e2e                # Playwright E2E terhadap stack Docker penuh
```

---

## Variabel Lingkungan Penting

| Nama | Default | Keterangan |
| --- | --- | --- |
| `APP_ENV` | `development` | Set `production` di produksi untuk mengaktifkan validasi fail-closed `WS_TOKEN_SECRET` |
| `WS_TOKEN_SECRET` | acak per proses (dev) | Kunci HMAC `ws_token`. **Wajib >= 32 byte di mode non-dev** (`openssl rand -hex 32`) |
| `MYSQL_USER`, `MYSQL_PASSWORD` | `notely`, `notely_secret` | Akun database aplikasi di Docker Compose (bukan `root`) |
| `MYSQL_ROOT_PASSWORD`, `MYSQL_DATABASE` | `secret`, `notepad_db` | Konfigurasi container MySQL di Docker Compose |
| `MYSQL_DSN` | loopback default | DSN langsung saat menjalankan backend di luar Docker |
| `ALLOWED_ORIGINS` | kosong | Origin tambahan untuk CORS & WebSocket (pisah koma) |
| `PROXY_HEADER` / `TRUSTED_PROXIES` | kosong (`X-Real-IP` + CIDR privat di Compose) | Header IP klien & daftar CIDR reverse proxy tepercaya |
| `CREATE_RATE_LIMIT` | `10` | Batas `POST /api/v1/notes` per IP per menit |
| `API_READ_RATE_LIMIT` / `API_WRITE_RATE_LIMIT` | `120` / `30` | Batas terpisah baca (`GET`/`HEAD`) vs tulis (`POST`/`PUT`/`PATCH`/`DELETE`); `API_RATE_LIMIT` menimpa keduanya |

---

## Roadmap & Keterbatasan Saat Ini

State WebSocket saat ini masih hidup di RAM satu instance (model *last-write-wins* seluruh dokumen). Perencanaan fase berikutnya:

| Phase | Fokus | Status |
| --- | --- | --- |
| Phase 0 (Hardening & Portfolio) | Fail-closed secret, validasi ketat, container non-root, Nginx hardening, governance & ADR | **Selesai** |
| Phase 1 (Integrity & CI Supply-Chain) | `NoteSessionService` rebase/backoff flush, graceful shutdown, WS heartbeat/DoS/revocation, CI lint/vuln/Trivy/SBOM/Cosign | **Selesai** |
| Phase 2 (Observability & DB Scale) | `/ready`, `/metrics` Prometheus, OpenTelemetry, keyset pagination, OpenAPI 3.1, benchmark `k6` | Direncanakan |
| Phase 3 (Multi-Replica & Retention) | Redis Pub/Sub backplane + limiter terdistribusi, retensi & leader lock cleanup, `testcontainers-go` | Direncanakan |
| Phase 4 (Flagship Features) | Kolaborasi CRDT (**Yjs** + awareness) & riwayat versi catatan (*diff* + *restore*) | Direncanakan |

Riwayat progres detail ada di [docs/ROADMAP_PROGRESS.md](docs/ROADMAP_PROGRESS.md).
