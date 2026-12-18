# Kontrak API (sampai Phase 2)

Basis REST: `/api/v1`. Di luar basis itu hanya ada `GET /health` dan WebSocket `/ws/notes/:slug`.
Semua body dan response REST berformat JSON. Seluruh respons error (termasuk 404 rute tidak dikenal, 413 `BodyLimit`, 429 rate limit, dan 500) memakai amplop JSON terstruktur dari `ErrorHandler` tunggal:
```json
{"error": {"code": "NOTE_NOT_FOUND", "message": "Catatan tidak ditemukan"}}
```
Kesalahan internal (500, `INTERNAL_ERROR`) selalu berpesan generik `Terjadi kesalahan pada server`; detailnya hanya ada di log.

Tidak ada spesifikasi OpenAPI/Swagger di repositori ini. Dokumen ini adalah satu-satunya kontrak API tertulis.

## Autentikasi

Tidak ada akun, sesi, atau token login. Hak akses ditentukan oleh slug di URL:

- `edit_slug` memberi akses `EDIT`, `view_slug` memberi akses `VIEW` (hanya baca). Keduanya berfungsi sebagai bearer token.
- Catatan berpassword butuh password lewat `POST /notes/:slug/verify`, yang mengembalikan `ws_token` untuk WebSocket.
  Password melindungi pembacaan isi (`GET` menyembunyikan `content`, WebSocket butuh token). `title` dan metadata lain
  tetap dikirim oleh `GET /notes/:slug`.
- **Password tidak diperiksa oleh `PUT /notes/:edit_slug` maupun `PATCH /notes/:edit_slug/settings`.** Kedua endpoint hanya
  memeriksa bahwa slug adalah `edit_slug`. Pemegang `edit_slug` bisa menimpa isi, mengganti, atau menghapus password tanpa
  mengetahui passwordnya. Perlakukan `edit_slug` sebagai kunci tertinggi.
- Header `X-Device-ID` (lihat bagian di bawah) hanya penanda daftar catatan perangkat, bukan autentikasi.

## Batas

| Batas | Nilai | Pelanggaran |
| --- | --- | --- |
| Judul | 255 karakter (bukan byte) | HTTP `413`, WS ditutup 1009 |
| Isi | 1 MiB (1.048.576 byte) | HTTP `413`, WS ditutup 1009 |
| Body request | 2 MiB + 4 KiB | `413` dari server sebelum handler jalan |
| Pesan WebSocket | 2 MiB + 4 KiB | Koneksi ditutup (1009) |
| `/api/v1/notes/*` (baca: `GET`/`HEAD`) | 120 permintaan/menit per IP (`API_READ_RATE_LIMIT` / `API_RATE_LIMIT`) | `429` JSON + `Retry-After: 60` |
| `/api/v1/notes/*` (tulis: `POST`/`PUT`/`PATCH`/`DELETE`) | 30 permintaan/menit per IP (`API_WRITE_RATE_LIMIT` / `API_RATE_LIMIT`) | `429` JSON + `Retry-After: 60` |
| `POST /notes` | 10 permintaan/menit per IP (`CREATE_RATE_LIMIT`) | `429` JSON + `Retry-After: 60` |
| `POST /notes/:slug/verify` | 10 permintaan/menit per IP+slug + *exponential lockout* per slug setelah 5 gagal | `429` JSON + `Retry-After` dinamis |
| WebSocket | maks. 20 koneksi/IP, 50 koneksi/room, token bucket 10 pesan/detik (burst 20) | WS ditutup `1008` |
| Semua `/api/v1/devices/me/*` | 120 permintaan/menit per IP | `429` JSON + `Retry-After: 60` |
| Tag per catatan | 10 tag, 32 karakter per tag | `409` / `400` |
| Pencarian | 1-5 istilah huruf/angka, minimal 2 karakter per istilah | `400` |
| Ukuran halaman daftar | maksimum 100 (bawaan 20) | dibatasi otomatis |

Batas `/api/v1/notes/*` dan `POST /notes` dihitung terpisah (satu permintaan `POST /notes` dihitung di keduanya).
`API_RATE_LIMIT` dan `CREATE_RATE_LIMIT` kosong, `0`, atau bukan bilangan bulat tidak negatif berarti memakai nilai bawaan
(nilai yang tidak valid juga memunculkan peringatan di log). `0` bukan "tanpa batas".
`GET /health` dan WebSocket tidak kena batas ini.

IP klien diambil dari header `PROXY_HEADER` bila di-set (di Docker Compose: `X-Real-IP` dari nginx).

## Device ID (header `X-Device-ID`)

Klien mengirim UUID perangkat di header `X-Device-ID` pada setiap permintaan API (UUID huruf besar atau kecil diterima dan
dinormalkan ke huruf kecil). Server memakainya untuk mencatat catatan yang dibuka dan untuk endpoint `/devices/me`.

- **Bukan autentikasi.** Siapa pun yang tahu UUID-nya bisa membaca daftar perangkat itu, termasuk `edit_slug`.
- Pada endpoint catatan (`/notes/...`), header yang hilang atau tidak valid diperlakukan seperti tidak ada: permintaan tetap
  berjalan, hanya tidak ada yang dicatat.
- Pencatatan terjadi pada `POST /notes` (role `EDIT`), `GET /notes/:slug` untuk catatan tanpa password (role mengikuti slug),
  dan `POST /notes/:slug/verify` yang berhasil. Kegagalan mencatat hanya masuk log dan tidak menggagalkan permintaan.
- Pada endpoint `/devices/me/*`, header yang hilang atau tidak valid menghasilkan `400`.

## Endpoint

### `POST /api/v1/notes`
Membuat catatan kosong.
- `201`: objek Note lengkap, termasuk `edit_slug` dan `view_slug`.
- `429`: melewati batas pembuatan.

### `GET /api/v1/notes/:slug`
`:slug` adalah `edit_slug` (akses `EDIT`) atau `view_slug` (akses `VIEW`, field `edit_slug` dikosongkan).
- `200`: objek Note. `content` dikosongkan bila `is_protected` true.
- `404`: slug tidak ada. `410`: catatan kedaluwarsa. `500`: error internal.

### `POST /api/v1/notes/:slug/verify`
Body: `{"password": "..."}`.
- `200`: `{"note": <Note>, "ws_token": "<token>"}`. Token berlaku 10 menit dan terikat ke id catatan. Catatan tanpa password
  selalu lolos (juga mendapat `ws_token`), berapa pun isi `password`.
- `400`: body bukan JSON yang valid.
- `401`: verifikasi gagal. Ini juga respons untuk slug yang tidak ada atau catatan yang kedaluwarsa (pesan tetap
  `Password salah`), jadi endpoint ini tidak membocorkan apakah sebuah slug ada.
- `404`: hanya bila catatan hilang di antara verifikasi dan pembacaan ulang (jarang).
- `429`: terlalu banyak percobaan.

### `PUT /api/v1/notes/:edit_slug`
Body: `{"title": "", "content": "", "version": 1}`. Judul kosong menjadi `Untitled Note`.
Penulisan disinkronkan melalui `NoteSessionService`: selain menyimpan ke MySQL dengan *optimistic locking*, room WebSocket aktif (bila ada) ikut diperbarui dan mem-broadcast ke klien.
- `200`: `{"version": <baru>, "status": "SAVED"}`.
- `400`: body bukan JSON yang valid (atau `version` bukan bilangan bulat tidak negatif).
- `403`: slug adalah `view_slug` (bukan `edit_slug`). `404`: slug tidak ada. `410`: kedaluwarsa. `500`: kesalahan server/DB.
- `409`: `version` usang. `413`: melewati batas ukuran.

### `PATCH /api/v1/notes/:edit_slug/settings`
Body: `{"password": "<8-72 byte UTF-8, atau kosong untuk hapus>", "ttl_hours": 24}`. `expires_in_hours` diterima sebagai alias `ttl_hours`.
Field yang tidak dikirim dibiarkan seperti semula. `password: ""` menghapus password, dan `ttl_hours: 0` menghapus kedaluwarsa.
Batas validasi: `password` (jika tidak kosong) wajib **8–72 byte UTF-8** (selaras batas maksimum bcrypt); `ttl_hours` wajib `0` atau antara **1 hingga 8760 jam** (1 tahun). Dialog Bagikan di frontend menawarkan 1, 24, 168 (7 hari), dan 720 (30 hari) jam, atau tanpa kedaluwarsa.
- `200`: `{"status": "SETTINGS_UPDATED"}`.
- `400`: body bukan JSON yang valid, panjang `password` di luar 8–72 byte, atau `ttl_hours` di luar `0` / `1..8760`.
- `403`: bukan `edit_slug`. `404`: slug tidak ada. `410`: kedaluwarsa.

### `GET /api/v1/devices/me/notes`
Daftar catatan perangkat (header `X-Device-ID` wajib). Catatan kedaluwarsa tidak ikut. Urutan: terakhir dibuka lebih dulu;
pada pencarian, jumlah istilah yang cocok di judul lebih dulu, lalu terakhir dibuka.

Query: `limit` (bawaan 20, maks 100), `offset` (bawaan 0), `tag` (dinormalkan, lihat di bawah), `q` (pencarian).
`q` kosong atau hanya spasi berarti daftar biasa. Semua istilah di `q` harus muncul di judul atau isi.
Catatan berpassword hanya cocok lewat judul dan tidak punya `snippet`.

```json
{
  "items": [
    {
      "note_id": "uuid",
      "slug": "edit_slug bila role EDIT, selain itu view_slug",
      "role": "EDIT",
      "title": "Notulen rapat",
      "is_protected": false,
      "expires_at": null,
      "last_edited_at": "RFC3339",
      "last_opened_at": "RFC3339",
      "tags": ["kerja"],
      "snippet": "hanya pada pencarian, maks. 160 karakter di sekitar istilah pertama"
    }
  ],
  "total": 1,
  "limit": 20,
  "offset": 0
}
```
- `200`. `items` selalu array (bukan `null`), `tags` juga.
- `400`: `X-Device-ID` tidak valid, `tag` tidak valid, atau `q` tidak punya istilah (huruf/angka, minimal 2 karakter).

### `DELETE /api/v1/devices/me/notes/:note_id`
Melepas catatan dari daftar perangkat. Catatannya tidak dihapus dan tag perangkat ini untuk catatan itu ikut terhapus.
- `204`. `400`: header tidak valid. `404`: catatan tidak ada di daftar perangkat ini.

### `POST /api/v1/devices/me/notes/:note_id/tags`
Body: `{"tag": "#Rapat Penting"}`. Tag dinormalkan: spasi di tepi dibuang, awalan `#` dibuang, huruf kecil, spasi di dalam
menjadi `-`. Hanya huruf, angka, `_`, `-`; 1 sampai 32 karakter. Idempoten.
- `200`: `{"tag": "rapat-penting"}` (bentuk tersimpan).
- `400`: tag atau body tidak valid. `404`: catatan tidak ada di daftar perangkat ini.
- `409`: catatan sudah punya 10 tag (tag yang sudah ada tetap diterima).

### `DELETE /api/v1/devices/me/notes/:note_id/tags/:tag`
Idempoten: menghapus tag yang tidak ada tetap `204`.
- `204`. `400`: tag tidak valid. `404`: catatan tidak ada di daftar perangkat ini.

### `GET /api/v1/devices/me/tags`
Tag perangkat beserta jumlah catatan yang belum kedaluwarsa, terbanyak lebih dulu lalu urut abjad.
- `200`: `{"tags": [{"tag": "kerja", "count": 3}]}` (`tags` selalu array).

### `GET /health`
`200` `{"status": "ok"}`. Tidak menyentuh database, jadi hanya menandakan proses backend hidup.

## CORS

Frontend dilayani same-origin lewat nginx atau proxy Vite, sehingga tidak ada header CORS secara default.
Isi `ALLOWED_ORIGINS` untuk mengizinkan frontend di origin lain memanggil API (juga berlaku untuk WebSocket).

## Objek Note

```json
{
  "id": "uuid",
  "edit_slug": "12 karakter, hanya pada akses EDIT",
  "view_slug": "12 karakter",
  "title": "Untitled Note",
  "content": "",
  "version": 1,
  "expires_at": null,
  "last_edited_at": "RFC3339",
  "created_at": "RFC3339",
  "updated_at": "RFC3339",
  "access_mode": "EDIT",
  "is_protected": false
}
```

## WebSocket `/ws/notes/:slug`

Handshake ditolak `403` bila header `Origin` ada dan host-nya berbeda dari `Host` request serta tidak ada di `ALLOWED_ORIGINS`.
Permintaan ke `/ws/...` yang bukan upgrade WebSocket dijawab `426 Upgrade Required`.
Untuk catatan berpassword, `ws_token` dari `/verify` terikat ke versi hash password (otomatis batal & sesi aktif diputus saat password diubah/dihapus) dan dapat dikirim melalui:
1. **Utama (browser):** header `Sec-WebSocket-Protocol: notely, notely-token.<ws_token>` (tanpa query string).
2. **Alternatif:** pesan JSON pertama dalam 5 detik `{"type":"AUTH","payload":{"token":"<ws_token>"}}`.
3. **Kompatibilitas lama:** query string `?token=<ws_token>`.

Close code: `1001` (server shutdown atau catatan kedaluwarsa), `1008` (catatan tidak tersedia, token salah/dicabut, batas koneksi, atau rate limit pesan terlampaui), `1009` (pesan/field melebihi batas).
Server mengirim **ping heartbeat setiap 25 detik** dan memperpanjang batas baca 60 detik pada setiap pesan atau pong, sehingga sesi baca-saja tetap hidup tanpa putus berkala. Klien frontend juga menyimpan antrean ketikan lokal saat koneksi putus dan menyinkronkannya setelah `INIT_STATE`.

Semua pesan teks JSON: `{"type": "...", "payload": {...}, "timestamp": "RFC3339"}`.

| Arah | `type` | `payload` |
| --- | --- | --- |
| Klien → server | `CONTENT_UPDATE` | `{title, content, sender_id}`. Diabaikan untuk akses `VIEW` |
| Server → klien | `INIT_STATE` | `{title, content, version, access_mode, active_users}` |
| Server → klien | `CONTENT_BROADCAST` | `{title, content, sender_id}` ke semua klien selain pengirim |
| Server → klien | `PRESENCE_UPDATE` | `{active_users}` |
| Server → klien | `SYNC_SAVED` | `{version, status: "SAVED"}` setelah flush ke MySQL (debounce 2 detik) |

Protokol ini akan diganti protokol biner Yjs di Phase 3.
