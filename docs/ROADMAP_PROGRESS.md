# Progres Roadmap

Tujuan: proyek pribadi/portofolio dengan CRDT (Yjs), riwayat versi, offline, daftar catatan berbasis device ID, export, dan editor kaya.
Setiap phase dikerjakan di branch sendiri dan di-merge lewat Pull Request.

| Phase | Branch | Task | Status |
| --- | --- | --- | --- |
| 0 Fondasi | `feat/phase-0-foundation` | 1 Test dan CI, 2 Migrasi, 3 Hardening | Selesai, PR #1 di-merge (CI hijau). Tindak lanjut: `fix/phase-0-followup`, PR #2 di-merge |
| 1 Editor dan tema | `feat/phase-1-editor-theme` | 4 Tema gelap, 5 CodeMirror 6, 6 Toolbar | Selesai, PR #3 di-merge |
| 2 Device, daftar, pencarian | `feat/phase-2-device-notes-search` | 7 Device ID, 8 Daftar, 9 Tag, 10 Pencarian, 11 Ekspor/impor device ID (+ QR, E2E Playwright, tindak lanjut review) | Selesai, PR #4 di-merge |
| 3 CRDT | `feat/phase-3-crdt-yjs` | 12 Relay Yjs, 13 Binding frontend, 14 Awareness, 15 Kompaksi | Belum |
| 4 Riwayat versi | `feat/phase-4-version-history` | 16 Snapshot dan API, 17 UI dan restore | Belum |
| 5 Offline | `feat/phase-5-offline-pwa` | 18 y-indexeddb, 19 PWA | Belum |
| 6 Export dan final | `feat/phase-6-export-finalization` | 20 Export HTML/PDF, 21 Finalisasi | Belum |

Dokumen ini adalah log keputusan dan hasil per phase, jadi sebagian kalimat menggambarkan keadaan pada saat phase itu dikerjakan.
Untuk perilaku saat ini, rujuk [API.md](API.md), [DATABASE.md](DATABASE.md), [ARCHITECTURE.md](ARCHITECTURE.md), dan [README](../README.md).

## Phase 0

### Task 1: Test dan CI
- Test unit: `pkg/slug`, `pkg/wstoken`, `usecase` (dengan `testutil.MemRepo`), `lib/noteFormat` (Vitest).
- Workflow `.github/workflows/ci.yml`: gofmt, `go vet`, `go test -race` (dengan MySQL 8), typecheck, `npm test`, `npm run build`, `docker compose build`. Sejak tindak lanjut Phase 2, langkah `docker compose build` diganti job `e2e` yang membangun lewat compose lalu menjalankan Playwright.
- `.gitattributes` memaksa LF untuk `*.go` agar `gofmt -l` bersih di Windows (`core.autocrlf=true`).
- Testing Library belum ditambahkan karena belum ada test komponen. Ditambahkan di Task 4.

### Task 2: Migrasi golang-migrate
- Migrasi di-embed ke binary dan dijalankan saat start. Ditambahkan `000001_create_notes_table.down.sql`.
- Mount `docker-entrypoint-initdb.d` dihapus. Port 3306 tidak lagi dipublikasikan. Kredensial dari `.env` (default dipertahankan agar `docker compose up` tetap jalan tanpa `.env`).
- Diuji: up, up ulang (idempoten), down, dan up di database lama tanpa `schema_migrations`. Diverifikasi juga lewat `docker compose up` pada volume kosong: tabel `notes` dan `schema_migrations` terbentuk.

### Task 3: Hardening
- Batas judul 255 karakter dan isi 1 MiB di satu tempat (`domain.ValidateNoteInput`). `413` untuk HTTP, close 1009 untuk WebSocket.
- Rate limit pembuatan dan verifikasi password. Tanpa `PROXY_HEADER`, Fiber memakai IP koneksi TCP, yaitu IP kontainer nginx bila lewat Docker, sehingga limiter 60/menit yang lama berlaku bersama untuk semua pengguna (dari dokumentasi Fiber, tidak diukur sebelum perubahan). Sekarang memakai `X-Real-IP` lewat `PROXY_HEADER`, dan port backend di host hanya di loopback agar header tidak bisa dipalsukan dari luar.
- Pengecekan Origin WebSocket. nginx kini meneruskan `Host $http_host` (dengan port) di `/ws/`.
- Log JSON dengan `slog`, pesan error 500 tidak lagi membocorkan detail.
- Perbaikan data race yang sudah ada: goroutine penulis WebSocket memakai `Conn` yang sudah dikembalikan ke pool setelah handler return. Handler kini menunggu goroutine itu selesai, dan penulisan diberi deadline 10 detik.

### Hasil verifikasi
- `gofmt -l .` kosong, `go vet ./...` bersih, `go test -race ./...` lolos (termasuk test integrasi MySQL dengan MySQL 8.0 di Docker).
- `npm run typecheck` dan `npm test` lolos.
- Stack Docker: create catatan lewat nginx, `429` setelah 10 permintaan, WebSocket dengan Origin asing `403`, log JSON.

### Catatan untuk phase berikutnya
- Sudah ditangani di tindak lanjut di bawah: pesan `413`/`429` di frontend, batas ukuran di klien, semantik `PATCH settings`, CORS, dan batas pembuatan yang bisa diatur.
- Dialog Bagikan selalu mengirim `ttl_hours` (default "Tidak kedaluwarsa") karena UI belum menerima `expires_at`. Menyimpan password di sana tetap mereset kedaluwarsa. Perlu diperbaiki bersama pekerjaan UI berikutnya.
- Penjelasan batasan Device ID (bukan autentikasi) ditambahkan di Phase 2 saat fiturnya ada.

## Phase 0: tindak lanjut (`fix/phase-0-followup`, PR #2)

Menutup temuan yang tersisa setelah PR #1.

- **Frontend, 413 dan 429:** `api/client.ts` tidak lagi gagal mem-parsing body non-JSON dan memberi pesan jelas untuk 413 dan 429. Pembuatan catatan dari editor yang gagal kini menampilkan pesan, bukan unhandled rejection.
- **Frontend, batas ukuran:** `lib/limits.ts` mencerminkan batas server (255 karakter, 1 MiB). Semua perubahan lokal di `useCollabNote` lewat satu fungsi yang menolak perubahan di atas batas dan menampilkan pesan. Impor file dicek sebelum dialog konfirmasi. Close code 1009 dari server juga ditampilkan.
- **`PATCH settings`:** field yang tidak dikirim dibiarkan seperti semula (sebelumnya menghapus). Dialog Bagikan tidak mengirim `password` bila catatan sudah berpassword dan kolomnya dikosongkan, sesuai placeholder "kosongkan untuk tetap". Error internal tidak lagi bocor sebagai `400`: kini `403`, `404`, `410`, atau `500` generik.
- **CORS:** tidak ada lagi `*`. Header CORS hanya dikirim untuk origin di `ALLOWED_ORIGINS`.
- **Rate limit:** limiter umum kini membalas JSON + `Retry-After`. Batas pembuatan catatan bisa diatur lewat `CREATE_RATE_LIMIT` untuk pengguna yang berbagi IP.
- **Pengujian:** saat tindak lanjut ini ditulis, logika `useCollabNote` dan banner `Editor` belum punya test. Sudah ditambahkan di Phase 1 Task 4 setelah Testing Library dipasang.

## Phase 1: Editor dan tampilan (`feat/phase-1-editor-theme`)

Tidak ada perubahan backend, API, skema database, atau environment variable.

### Task 4: Tema gelap
- Preferensi Sistem, Terang, Gelap lewat satu tombol "Tema" yang berputar. Tombol ada di toolbar editor, dan di halaman lain sebagai tombol mengambang (`/new`, 404, gerbang password). Sejak Phase 2, tombol di Home berada di header halaman, bukan mengambang.
- Semua halaman dan pratinjau (Markdown, JSON, CSV, kode, dialog Bagikan) punya varian `dark:`. Kelas yang berulang dipusatkan di `lib/ui.ts`.
- Testing Library, jsdom, dan user-event ditambahkan. Test untuk hook dan komponen yang sebelumnya tertunda dari Phase 0 (`useCollabNote` batas ukuran dan close code 1009, banner `Editor`) ikut ditambahkan.

### Task 5: CodeMirror 6
- Textarea diganti `CodeEditor`: syntax highlight untuk Markdown, JSON, JS/TS, Python, Go, Rust, Java, SQL, CSS, HTML, XML, YAML, shell, TOML, INI (dimuat lazy), nomor baris, undo/redo, dan pembungkus baris. Protokol WebSocket lama tidak berubah.
- Keputusan desain: sinkronisasi dari luar memakai diff minimal dan tidak masuk riwayat undo. Ini juga persiapan untuk Yjs di Phase 3, yang akan memakai undo manager sendiri.
- Batas 1 MiB dijaga langsung di editor (pengetikan dan tempel ditolak, banner tampil).

### Task 6: Toolbar
- Tebal, miring, kode inline, tautan, judul 1 sampai 3, daftar poin, bernomor, centang, kutipan, blok kode, undo, redo. Tombol Buka file dan Unduh dipindah ke toolbar. Mode hanya-baca hanya menampilkan Unduh.
- Perintah Markdown berupa fungsi murni dan diuji: toggle (pasang lalu lepas), banyak seleksi, penomoran, indentasi daftar, dan miring di dalam tebal.
- Pratinjau Markdown kini menampilkan daftar centang sebagai kotak centang nonaktif.
- Penyimpangan dari rencana: alat Markdown tampil juga untuk catatan teks polos, bukan hanya Markdown, supaya terlihat pada catatan baru sebelum isinya terdeteksi sebagai Markdown.

### Hasil verifikasi
- `npm run typecheck`, `npm test` (13 file, 77 test), dan `npm run build` lolos. Backend tidak berubah (test Phase 0 tetap hijau).
- Dicek di Chrome headless terhadap stack Docker asli: editor terang dan gelap, viewer terang dan gelap, WebSocket tersambung. Satu cacat ditemukan dan diperbaiki: latar editor gelap awalnya abu-abu bawaan oneDark.

### Catatan untuk phase berikutnya
- Bundle utama 517 kB (169 kB gzip) karena CodeMirror, di atas ambang peringatan Vite 500 kB. Bahasa sudah dipisah. Pemisahan lebih lanjut ditunda.
- Interaksi nyata di browser (mengetik, klik toolbar, pintasan) awalnya hanya diuji lewat jsdom dan screenshot. Sekarang tercakup E2E Playwright (toolbar, pintasan, undo, tema). Tempel teks besar (di atas 1 MiB) belum punya skenario E2E; batasnya diuji di tingkat komponen dan backend.
- Pada boot pertama dengan volume kosong, backend sempat restart beberapa kali karena healthcheck MySQL lulus saat server inisialisasi sementara masih jalan. Sudah diperbaiki: backend mencoba ulang koneksi (lihat "Tindak lanjut setelah review" Phase 2).
- Dialog Bagikan masih mereset kedaluwarsa (lihat catatan Phase 0).

## Phase 2: Perangkat, daftar, tag, pencarian (`feat/phase-2-device-notes-search`, PR #4)

Migrasi baru: `000002_create_device_notes`, `000003_create_device_note_tags`. Environment variable baru: `API_RATE_LIMIT`
(ditambahkan pada tindak lanjut review di bawah).

### Task 7: Device ID dan pencatatan
- Klien membuat UUID (dengan cadangan `getRandomValues` di konteks non-HTTPS dan cadangan memori bila `localStorage` diblokir) dan mengirimnya sebagai `X-Device-ID`.
- `device_notes` mencatat catatan yang dibuat/dibuka. Role `EDIT` tidak turun. Catatan berpassword dicatat hanya setelah `/verify` berhasil. Header tidak valid tidak menggagalkan endpoint catatan.
- `last_opened_at` memakai presisi milidetik (`TIMESTAMP(3)`). Dengan presisi detik, catatan yang dibuka dalam detik yang sama berurutan acak (ketahuan saat uji di browser).

### Task 8: Daftar catatan
- `GET/DELETE /api/v1/devices/me/notes`. Halaman `/` kini daftar catatan perangkat, dan `/new` memegang perilaku lama `/` (buat catatan lalu buka). Pada pemuatan pertama, perangkat tanpa satu pun catatan langsung dialihkan ke `/new` agar alur satu klik untuk pengguna baru tidak hilang. Pengalihan ini tidak berlaku saat daftar dikosongkan sendiri, saat pemuatan gagal, atau setelah mengimpor kode perangkat yang kosong.
- Melepas catatan dari daftar tidak menghapus catatannya. Ada konfirmasi karena tautan edit hilang dari daftar.

### Task 9: Tag
- Tag per perangkat, maks. 10 per catatan, dinormalkan (huruf kecil, `#` dibuang, spasi jadi `-`), validasi sama di klien dan server (diuji di keduanya). Filter tag dan daftar tag dengan jumlah.
- Batas 10 tag ditegakkan atomik di repository: transaksi yang mengunci baris `device_notes` (`SELECT ... FOR UPDATE`), menghitung, lalu menyisipkan. Awalnya dicek di usecase sebelum insert (tidak atomik). Tes konkurensi (30 permintaan paralel, hasil harus tepat 10) terbukti gagal tanpa kunci (30 tag tersimpan) dan lulus dengan kunci.
- Bug yang ditangkap test: handler awalnya memperlakukan `nil` dari pembuat respons sebagai "bukan error dikenal", sehingga semua error tag menjadi 500. Diperbaiki sebelum commit.

### Task 10: Pencarian
- **Menyimpang dari rencana:** tidak memakai FULLTEXT ngram. Stopword bahasa Inggris bawaan InnoDB membuang token 2 karakter (`at`, `an`, `in`, ...) sehingga "rapat" dan "mingguan" tidak ketemu, dan frasa panjang menghasilkan kecocokan palsu. Dicoba langsung di MySQL 8.0 sebelum diputuskan. Dipakai `LIKE` per istilah pada catatan milik satu perangkat (detail dan jalur upgrade di `docs/DATABASE.md`).
- Semua istilah harus muncul (AND), tanpa membedakan huruf besar/kecil, termasuk sebagian kata. Operator dan tanda baca menjadi pemisah. Catatan berpassword hanya cocok lewat judul dan tanpa cuplikan.
- Frontend: debounce 300 ms, penanda kata (`<mark>`), cuplikan, dan penjaga respons basi.

### Task 11: Ekspor/impor kode perangkat
- Dialog "Perangkat": kode disamarkan bawaan, bisa ditampilkan dan disalin, dengan peringatan bahwa kode ini bukan akun. Impor menolak format tidak valid, meminta konfirmasi, lalu memeriksa jumlah catatan pada kode baru supaya salah ketik terlihat.
- QR (opsional di rencana) ditambahkan setelah review, lihat "Tindak lanjut setelah review" di bawah.

### Hasil verifikasi
- Backend: `gofmt` bersih, `go vet` bersih, `go test -race` lolos termasuk test integrasi MySQL 8.0 (migrasi up/down tiga tabel, `Touch`, daftar, tag, pencarian dengan data berbahasa Indonesia, kepemilikan lintas perangkat, CASCADE, presisi urutan).
- Frontend: `npm run typecheck`, `npm test`, dan `npm run build` lolos.
- Smoke test di Chrome headless (CDP) terhadap stack Docker asli: menyiapkan catatan lewat API, daftar tampil sesuai urutan terakhir dibuka, filter tag, pencarian dengan penanda kata, dialog kode perangkat (terang dan gelap), membuka catatan dari daftar memindahkannya ke atas, kode perangkat lain mendapat daftar kosong, dan isi catatan berpassword tidak bisa ditemukan.

### Catatan untuk phase berikutnya
- Pencarian memindai catatan milik satu perangkat. Cukup untuk ratusan catatan per perangkat.
- Interaksi klik dan ketik di browser awalnya hanya diuji lewat skrip CDP sekali jalan. Sudah diganti suite E2E Playwright otomatis di CI (lihat "Tindak lanjut setelah review"). Task 15 dan 21 tinggal menambah skenario untuk protokol Yjs, offline, riwayat, dan export.
- Pencatatan terjadi saat catatan dibuka lewat REST. Catatan yang hanya diedit lewat WebSocket tanpa memuat ulang tetap sudah tercatat saat pertama dibuka, jadi tidak ada celah. Bila nanti ada klien yang langsung ke WebSocket tanpa REST, pencatatan perlu ditambahkan di sana.
- Menghapus data browser membuat kode perangkat baru dan daftar lama tidak terlihat sampai kodenya diimpor kembali.

### Tindak lanjut setelah review

Keputusan yang diambil setelah laporan Phase 2:

- **Pencarian tetap `LIKE`** (bukan FULLTEXT). Alasan teknis ada di [DATABASE.md](DATABASE.md#pencarian).
- **Batas 10 tag atomik** dan **`/` kembali satu klik untuk pengguna baru**: sudah dijelaskan pada Task 8 dan 9.
- **QR untuk kode perangkat** (`qrcode-generator`). Isinya hanya kode itu sendiri, bukan tautan impor: tautan yang otomatis
  menerapkan kode memungkinkan pihak lain memindahkan perangkat korban ke kode miliknya lalu membaca catatan yang dibuat
  sesudahnya. QR tampil hanya bersama kode yang ditampilkan, selalu hitam di atas putih, digambar sebagai SVG tanpa `innerHTML`.
  Keterbacaannya dibuktikan dengan mendekode hasil render memakai `jsqr`, dan tes memuat kontrol negatif (QR rusak tidak terbaca).
  Pemindaian lewat kamera di dalam aplikasi tidak dibuat: pengguna memindai dengan aplikasi kamera ponsel lalu menempel teksnya.
- **Suite E2E Playwright** (`frontend/e2e/`, 7 skenario) berjalan di CI terhadap stack penuh, menggantikan job `docker compose build`:
  1. pengguna baru: `/` membuat catatan, ketikan tersimpan ke MySQL (diperiksa lewat API), muat ulang, muncul di daftar;
  2. toolbar Markdown, pintasan, dan undo;
  3. daftar: pencarian (termasuk kata "rapat" yang rusak pada FULLTEXT), penanda kata, filter tag, tambah/hapus tag, lepas dari daftar;
  4. kolaborasi dua browser: penulis mengetik, pembaca (tautan baca) melihatnya real-time dan tidak bisa mengubah;
  5. kode perangkat: dipakai di browser lain, QR tampil, kode tersimpan setelah muat ulang;
  6. catatan berpassword: gerbang, masuk daftar hanya setelah verifikasi, isi tidak bisa dicari tetapi judul bisa;
  7. tema bertahan setelah muat ulang.

  Diverifikasi: 7 lulus, 21 lulus pada `--repeat-each=3` (tidak ada tes acak), dan satu skenario terbukti gagal saat backend dimatikan.
- **Dua perubahan backend untuk mendukung E2E:** `API_RATE_LIMIT` (batas umum `/api/v1/notes/*` yang sebelumnya tetap 60/menit) dan
  koneksi MySQL yang diulang hingga 30 kali dengan jeda 2 detik. Yang kedua juga memperbaiki restart berulang pada boot pertama
  (dicatat di Phase 1). Pada pengujian, backend menunggu MySQL dengan 3 percobaan ulang dan tidak restart.
- `frontend/.dockerignore` ditambahkan: konteks build frontend sebelumnya mengirim ~22 MB karena menyertakan `node_modules`.

Hasil verifikasi akhir: backend `gofmt` bersih, `go vet` bersih, `go test -race` lolos (termasuk integrasi MySQL 8.0 dan tes
konkurensi tag); frontend typecheck, 153 test unit, dan build lolos; E2E 7 skenario lolos.

Yang masih terbuka: skenario E2E untuk tempel teks besar (di atas 1 MiB) dan untuk koneksi WebSocket yang putus lalu tersambung
ulang. Keduanya berkaitan dengan protokol baru Phase 3 dan offline Phase 5, jadi ditambahkan bersama fitur itu.

## Audit keselarasan dokumentasi (`docs/sync-documentation-with-code`)

Audit seluruh dokumen terhadap kode pada `master` setelah PR #4. Kode tidak diubah. Yang diperbaiki hanya dokumen: README,
`docs/API.md`, `docs/DATABASE.md`, `docs/ARCHITECTURE.md`, dan dokumen ini (urutan bagian dan status).

Temuan pada kode yang **tidak diubah** karena di luar lingkup audit, dicatat untuk keputusan berikutnya:

- `PUT /notes/:edit_slug` dan `PATCH /notes/:edit_slug/settings` tidak memeriksa password. Pemegang `edit_slug` bisa menimpa isi dan
  mengganti atau menghapus password catatan berpassword. Sekarang tercatat di API.md dan README.
- Koneksi WebSocket yang tidak mengirim pesan selama 60 detik ditutup server (tidak ada ping dari server maupun klien). Frontend
  menyambung ulang otomatis, jadi dampaknya hanya sambungan ulang berkala pada tautan yang hanya membaca. Protokol Phase 3 sebaiknya
  menambah ping/awareness berkala.
- Komentar di `backend/internal/domain/device.go` (`MinTermRunes` dan `SearchTerms`) masih menyebut FULLTEXT, padahal pencarian memakai `LIKE`.
  `domain.ErrInvalidPassword` didefinisikan tetapi tidak dipakai di mana pun.
