# Progres Roadmap

Tujuan: proyek pribadi/portofolio dengan CRDT (Yjs), riwayat versi, offline, daftar catatan berbasis device ID, export, dan editor kaya.
Setiap phase dikerjakan di branch sendiri dan di-merge lewat Pull Request.

| Phase | Branch | Task | Status |
| --- | --- | --- | --- |
| 0 Fondasi | `feat/phase-0-foundation` | 1 Test dan CI, 2 Migrasi, 3 Hardening | Selesai, PR #1 di-merge (CI hijau). Tindak lanjut: `fix/phase-0-followup` |
| 1 Editor dan tema | `feat/phase-1-editor-theme` | 4 Tema gelap, 5 CodeMirror 6, 6 Toolbar | Selesai, PR #3 di-merge |
| 2 Device, daftar, pencarian | `feat/phase-2-device-notes-search` | 7 Device ID, 8 Daftar, 9 Tag, 10 Pencarian, 11 Ekspor/impor device ID | Selesai, menunggu review PR |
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

## Phase 2: Perangkat, daftar, tag, pencarian (`feat/phase-2-device-notes-search`)

Migrasi baru: `000002_create_device_notes`, `000003_create_device_note_tags`. Tidak ada environment variable baru.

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
- QR (opsional di rencana) tidak dibuat.

### Hasil verifikasi
- Backend: `gofmt` bersih, `go vet` bersih, `go test -race` lolos termasuk test integrasi MySQL 8.0 (migrasi up/down tiga tabel, `Touch`, daftar, tag, pencarian dengan data berbahasa Indonesia, kepemilikan lintas perangkat, CASCADE, presisi urutan).
- Frontend: `npm run typecheck`, `npm test`, dan `npm run build` lolos.
- Smoke test di Chrome headless (CDP) terhadap stack Docker asli: menyiapkan catatan lewat API, daftar tampil sesuai urutan terakhir dibuka, filter tag, pencarian dengan penanda kata, dialog kode perangkat (terang dan gelap), membuka catatan dari daftar memindahkannya ke atas, kode perangkat lain mendapat daftar kosong, dan isi catatan berpassword tidak bisa ditemukan.

### Catatan untuk phase berikutnya
- Pencarian memindai catatan milik satu perangkat. Cukup untuk ratusan catatan per perangkat.
- Interaksi klik dan ketik di browser baru diuji lewat skrip CDP sekali jalan, belum E2E otomatis di CI (Task 15 dan 21).
- Pencatatan terjadi saat catatan dibuka lewat REST. Catatan yang hanya diedit lewat WebSocket tanpa memuat ulang tetap sudah tercatat saat pertama dibuka, jadi tidak ada celah. Bila nanti ada klien yang langsung ke WebSocket tanpa REST, pencatatan perlu ditambahkan di sana.
- Menghapus data browser membuat kode perangkat baru dan daftar lama tidak terlihat sampai kodenya diimpor kembali.

## Phase 1: Editor dan tampilan (`feat/phase-1-editor-theme`)

Tidak ada perubahan backend, API, skema database, atau environment variable.

### Task 4: Tema gelap
- Preferensi Sistem, Terang, Gelap lewat satu tombol "Tema" yang berputar. Tombol ada di toolbar editor dan sebagai tombol mengambang di Home, 404, dan gerbang password.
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
- Interaksi nyata di browser (mengetik, klik toolbar, pintasan, tempel besar) belum diuji otomatis. Baru ada test jsdom dan screenshot visual. Test E2E dijadwalkan di Task 15 dan 21.
- Pada boot pertama dengan volume kosong, backend sempat restart beberapa kali karena healthcheck MySQL lulus saat server inisialisasi sementara masih jalan. Pulih sendiri berkat `restart: unless-stopped`, tapi sebaiknya backend mencoba ulang koneksi.
- Dialog Bagikan masih mereset kedaluwarsa (lihat catatan Phase 0).

## Phase 0: tindak lanjut (`fix/phase-0-followup`)

Menutup temuan yang tersisa setelah PR #1.

- **Frontend, 413 dan 429:** `api/client.ts` tidak lagi gagal mem-parsing body non-JSON dan memberi pesan jelas untuk 413 dan 429. Pembuatan catatan dari editor yang gagal kini menampilkan pesan, bukan unhandled rejection.
- **Frontend, batas ukuran:** `lib/limits.ts` mencerminkan batas server (255 karakter, 1 MiB). Semua perubahan lokal di `useCollabNote` lewat satu fungsi yang menolak perubahan di atas batas dan menampilkan pesan. Impor file dicek sebelum dialog konfirmasi. Close code 1009 dari server juga ditampilkan.
- **`PATCH settings`:** field yang tidak dikirim dibiarkan seperti semula (sebelumnya menghapus). Dialog Bagikan tidak mengirim `password` bila catatan sudah berpassword dan kolomnya dikosongkan, sesuai placeholder "kosongkan untuk tetap". Error internal tidak lagi bocor sebagai `400`: kini `403`, `404`, `410`, atau `500` generik.
- **CORS:** tidak ada lagi `*`. Header CORS hanya dikirim untuk origin di `ALLOWED_ORIGINS`.
- **Rate limit:** limiter umum kini membalas JSON + `Retry-After`. Batas pembuatan catatan bisa diatur lewat `CREATE_RATE_LIMIT` untuk pengguna yang berbagi IP.
- **Belum diuji otomatis:** logika di `useCollabNote` dan `Editor` (butuh Testing Library, direncanakan di Task 4). Yang diuji: `checkLimits`, `api/client`, dan seluruh sisi backend.
