# Arsitektur (sampai Phase 2)

```mermaid
flowchart LR
  B[Browser React + TS] -- "/api, /ws" --> N[nginx]
  N -- "X-Real-IP, Host" --> A[Fiber app]
  subgraph Backend Go
    A --> MW[middleware: accessLog slog, CORS, limiter, device ID, Origin check WS]
    MW --> H[delivery/http: note_handler, device_handler, endpoint WebSocket]
    H -- "ServeWebSocket" --> W[delivery/ws Hub + Room]
    H --> U[usecase: Note, Device]
    W --> U
    U --> D[domain]
    U --> R[repository/mysql: Note, DeviceNote]
    WK[worker cleanup] --> R
    MIG[Migrate saat start] --> DB
  end
  R --> DB[(MySQL)]
```

Arah dependensi: `delivery` → `usecase` → `domain` ← `repository`. Paket `domain` hanya berisi entitas, aturan validasi, dan
antarmuka repository; `usecase` bergantung pada antarmuka itu, bukan pada MySQL. Handler WebSocket (`ServeWebSocket`) berada
di `delivery/http/note_handler.go`, sedangkan `delivery/ws` hanya berisi `Hub` dan `Room`.

- `delivery/http/app.go` merakit aplikasi (`NewApp`): batas body, `ProxyHeader`, log akses, CORS (hanya untuk `ALLOWED_ORIGINS`), rate limit.
- Urutan middleware: `accessLog` → CORS (hanya bila `ALLOWED_ORIGINS` diisi) → limiter `/api/v1/notes` (default 60/menit) →
  `deviceIDMiddleware` (`/api/v1`) → grup `/api/v1/devices/me` (limiter 120/menit, lalu `requireDevice`) → rute catatan
  (`POST /` dengan limiter pembuatan, `POST /:slug/verify` dengan limiter per IP dan slug). Rute `/ws` punya pemeriksaan Origin
  sendiri (403 bila asing, 426 bila bukan upgrade). `/health` tidak melewati limiter.
- Validasi ukuran ada di `domain.ValidateNoteInput`, dipakai oleh `usecase.SaveContent` dan oleh reader WebSocket.
- Handler WebSocket menunggu goroutine penulis selesai sebelum return, karena Fiber mengembalikan `Conn` ke pool saat handler return.
- Log: JSON ke stdout (`log/slog`). Log akses memakai path tanpa query string agar token WS tidak tercatat.

## Perangkat, daftar catatan, tag, dan pencarian (Phase 2)

```mermaid
flowchart LR
  B[Browser] -- "X-Device-ID di setiap request" --> MW[deviceIDMiddleware]
  MW --> NH[NoteHandler: create / get / verify]
  MW --> DH[DeviceHandler: /devices/me/*]
  NH -- "touch (best-effort)" --> DU[DeviceUsecase]
  DH --> DU
  DU --> DR[(device_notes)]
  DU --> TR[(device_note_tags)]
  DR -- "FK ON DELETE CASCADE" --> N[(notes)]
  TR -- "FK ON DELETE CASCADE" --> DR
```

- **Pencatatan:** `NoteHandler` memanggil `DeviceUsecase.Touch` setelah `POST /notes`, `GET /notes/:slug` (hanya catatan tanpa password), dan `POST /notes/:slug/verify` yang berhasil. Kegagalannya hanya masuk log supaya catatan tetap terbuka. Role `EDIT` tidak turun jadi `VIEW`.
- **Middleware device ID:** header yang tidak valid diperlakukan seperti tidak ada. Hanya grup `/devices/me` yang menolaknya (`400`).
- **Kepemilikan:** setiap query repository selalu memakai `device_id` dari header, tidak pernah dari parameter. Perangkat lain mendapat `404` untuk catatan/tag milik perangkat ini.
- **Daftar:** tiga query per permintaan: `COUNT(*)` untuk `total`, satu `SELECT` daftar dari `device_notes JOIN notes` (dengan filter kedaluwarsa, filter tag lewat `EXISTS`, dan pencarian `LIKE` per istilah, diurutkan terakhir dibuka atau jumlah istilah di judul), lalu satu query untuk tag semua baris di halaman itu. Slug yang dikembalikan mengikuti role.
- **Pencarian:** istilah dari `domain.SearchTerms` (huruf/angka saja, jadi aman disisipkan sebagai parameter `LIKE`). Catatan berpassword hanya dicocokkan lewat judul dan `snippet`-nya `NULL` (isinya tidak dibuka). Alasan tidak memakai FULLTEXT ada di [DATABASE.md](DATABASE.md#pencarian).
- **Frontend:** `HomePage` memegang state daftar, filter tag, dan query (debounce 300 ms). Hanya respons permintaan terbaru yang dipakai (penghitung `requestId`), jadi hasil pencarian lama tidak menimpa yang baru. `/` adalah daftar (dan pada pemuatan pertama dialihkan ke `/new` bila perangkat belum punya catatan sama sekali), `/new` membuat catatan dan membukanya. `DeviceSettingsModal` menampilkan/menyalin kode (disamarkan bawaan) dan menerapkan kode dari perangkat lain setelah konfirmasi, lalu memeriksa jumlah catatannya untuk mendeteksi salah ketik.
- **QR:** `QrCode` menggambar matriks dari `qrcode-generator` (level koreksi M) sebagai SVG berisi satu `rect` putih dan satu `path` hitam, tanpa `innerHTML`, dengan zona hening 4 modul. QR selalu hitam di atas putih meski tema gelap, karena pemindai butuh kontras, dan hanya tampil bersamaan dengan kode yang ditampilkan (sama sensitifnya). QR hanya memuat kode apa adanya, bukan tautan: mengimpor dari tautan otomatis akan memungkinkan pihak lain memindahkan perangkat Anda ke kode miliknya dan membaca catatan yang Anda buat sesudahnya. Test membuktikan keterbacaan dengan mendekodenya memakai `jsqr`.

## Frontend: rute dan halaman daftar

| Rute | Halaman | Perilaku |
| --- | --- | --- |
| `/` | `HomePage` | Daftar catatan perangkat. Pada pemuatan pertama, perangkat tanpa catatan dialihkan ke `/new` |
| `/new` | `NewNotePage` | `POST /notes` lalu pindah ke `/e/:edit_slug` (tanpa riwayat) |
| `/e/:slug` | `EditorPage` | Editor (akses `EDIT`), gerbang password bila catatan berpassword |
| `/v/:slug` | `ViewerPage` | Editor hanya-baca (akses `VIEW`), gerbang password bila perlu |
| `/404` dan `*` | `NotFoundPage` | Rute lain dialihkan ke `/404` |

```mermaid
flowchart TD
  HP[HomePage] --> NL[NoteList: baris, tag, penanda kata]
  HP --> DM[DeviceSettingsModal]
  HP --> UD[useDebounced 300 ms]
  HP --> S[lib/search + lib/tags: validasi sama dengan server]
  DM --> Q[QrCode: SVG dari qrcode-generator]
  DM --> DI[lib/deviceId: UUID di localStorage]
  HP --> AC[api/client]
  AC -- "header X-Device-ID" --> DI
```

## Frontend (Phase 1)

```mermaid
flowchart TD
  P[EditorPage / ViewerPage] --> H[useCollabNote: WS, debounce, batas ukuran]
  P --> E[Editor]
  E --> T[EditorToolbar]
  E --> C[CodeEditor: CodeMirror 6]
  E --> V[PreviewPane / MarkdownView]
  E --> TT[ThemeToggle]
  T -- "runCommand" --> M[lib/markdownCommands: perintah murni]
  C -- "extraKeymap" --> M
  C --> L[lib/editorLanguage: bahasa dimuat lazy]
  C --> D[lib/editorDiff: perubahan minimal]
  C --> TH[useIsDark]
  TT --> TS[useTheme: store tema + class dark di html]
  TH --> TS
```

- **Editor:** `CodeEditor` dibuat sekali. `value` dari luar (kolaborator, impor) disinkronkan sebagai satu perubahan minimal (`diffChange`) dengan anotasi `external`: kursor pengguna tidak melompat, perubahan itu tidak masuk riwayat undo, dan tidak memicu `onChange` balik. Pada mode pratinjau, editor disembunyikan tetapi tidak di-unmount, jadi undo dan kursor tetap ada.
- **Batas ukuran:** `transactionFilter` di `CodeEditor` membatalkan pengetikan atau tempel yang membuat isi melewati 1 MiB dan melapor lewat `onLimit` (banner). `useCollabNote` tetap memeriksa sebagai pengaman kedua.
- **Bahasa:** dipilih dari `detectFormat(...).language` dan dimuat dengan `import()` per bahasa, jadi tidak ada di bundle awal. Bahasa tanpa pemuat (teks, CSV) tampil polos.
- **Toolbar dan pintasan:** semua perintah Markdown adalah fungsi `(state) => TransactionSpec` yang diuji tanpa DOM. Toolbar dan keymap (`Ctrl/⌘+B`, `I`, `E`, `K`) memakai fungsi yang sama. Alat Markdown tampil untuk format Markdown dan teks polos, karena catatan baru berformat teks sampai isinya terdeteksi sebagai Markdown.
- **Tema:** `useTheme` adalah store tingkat modul (`useSyncExternalStore`) yang menyimpan pilihan di `localStorage` (`notely-theme`) dan mengatur class `dark` pada `<html>`. Skrip kecil di `index.html` menerapkan class itu sebelum render pertama agar tidak berkedip. Tailwind memakai `darkMode: 'class'`.

## Test

| Lapisan | Lokasi | Catatan |
| --- | --- | --- |
| Domain, `pkg`, dan `cmd/api` | `internal/domain`, `pkg/slug`, `pkg/wstoken`, `cmd/api` | Normalisasi device ID/tag/istilah pencarian, slug, token WS, dan `retry` |
| Usecase | `internal/usecase` | Memakai `testutil.MemRepo` dan `testutil.MemDeviceRepo` |
| HTTP dan WebSocket | `internal/delivery/http` | Server nyata di `127.0.0.1:0`, rate limit, batas ukuran, Origin, endpoint `/devices/me`, pencatatan perangkat |
| Repository dan migrasi | `internal/repository/mysql` | Butuh `TEST_MYSQL_DSN`, jika tidak dilewati. CI memakai service container MySQL 8 |
| Frontend, logika murni | `frontend/src/lib/*.test.ts`, `src/api/*.test.ts` | Vitest, environment Node |
| Frontend, hook dan komponen | `frontend/src/**/*.test.tsx` | Vitest + Testing Library, `// @vitest-environment jsdom`. `src/test/setup.ts` men-stub pengukuran teks untuk CodeMirror |
| E2E | `frontend/e2e/*.spec.ts` | Playwright terhadap stack penuh (nginx + backend + MySQL), 7 skenario. Berurutan (satu worker) karena berbagi satu backend dan satu IP. CI memakai Chromium bawaan, lokal memakai Chrome terpasang. Batas rate dilonggarkan lewat `CREATE_RATE_LIMIT` dan `API_RATE_LIMIT` |

Di CI, job `e2e` (menggantikan job build Docker terpisah) menjalankan `docker compose up --build`, menunggu `/health`, lalu
`npm run e2e`. Bila gagal, laporan Playwright diunggah sebagai artefak dan log container dicetak.

## Startup backend

`cmd/api/main.go` mencoba koneksi MySQL hingga 30 kali dengan jeda 2 detik (`retry`), lalu menjalankan migrasi sekali.
Hanya koneksi yang diulang karena kegagalan migrasi bukan masalah sementara. Ini menutup balapan boot pertama: healthcheck
MySQL bisa lulus saat server inisialisasi sementara masih berjalan, lalu MySQL restart sebentar.
