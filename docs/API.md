# Kontrak API (berlaku sampai Phase 1, tidak berubah sejak Phase 0)

Basis: `/api/v1`. Semua body dan response berformat JSON. Error berbentuk `{"error": "<pesan>"}`.
Kesalahan internal (500) selalu berpesan generik `Terjadi kesalahan pada server`; detailnya hanya ada di log.

## Batas

| Batas | Nilai | Pelanggaran |
| --- | --- | --- |
| Judul | 255 karakter (bukan byte) | HTTP `413`, WS ditutup 1009 |
| Isi | 1 MiB (1.048.576 byte) | HTTP `413`, WS ditutup 1009 |
| Body request | 2 MiB + 4 KiB | `413` dari server sebelum handler jalan |
| Pesan WebSocket | 2 MiB + 4 KiB | Koneksi ditutup (1009) |
| Semua `/api/v1/notes/*` | 60 permintaan/menit per IP | `429` JSON + `Retry-After: 60` |
| `POST /notes` | 10 permintaan/menit per IP (env `CREATE_RATE_LIMIT`) | `429` JSON + `Retry-After: 60` |
| `POST /notes/:slug/verify` | 10 permintaan/menit per IP dan slug | `429` JSON + `Retry-After: 60` |

IP klien diambil dari header `PROXY_HEADER` bila di-set (di Docker Compose: `X-Real-IP` dari nginx).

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
- `200`: `{"note": <Note>, "ws_token": "<token>"}`. Token berlaku 10 menit dan terikat ke id catatan.
- `401`: password salah. `404`: catatan tidak ada. `429`: terlalu banyak percobaan.

### `PUT /api/v1/notes/:edit_slug`
Body: `{"title": "", "content": "", "version": 1}`. Judul kosong menjadi `Untitled Note`.
- `200`: `{"version": <baru>, "status": "SAVED"}`.
- `400`: body tidak valid. `403`: bukan `edit_slug`. `409`: `version` usang. `413`: melewati batas ukuran.

### `PATCH /api/v1/notes/:edit_slug/settings`
Body: `{"password": "<atau kosong untuk hapus>", "ttl_hours": 24}`. `expires_in_hours` diterima sebagai alias `ttl_hours`.
Field yang tidak dikirim dibiarkan seperti semula. `password: ""` menghapus password, dan `ttl_hours` ≤ 0 menghapus kedaluwarsa.
- `200`: `{"status": "SETTINGS_UPDATED"}`.
- `400`: body tidak valid. `403`: bukan `edit_slug`. `404`: tidak ada. `410`: kedaluwarsa.

Sebelum perubahan ini, field yang tidak dikirim menghapus nilai lamanya (mengirim hanya `ttl_hours` menghapus password).

## CORS

Frontend dilayani same-origin lewat nginx atau proxy Vite, sehingga tidak ada header CORS secara default.
Isi `ALLOWED_ORIGINS` untuk mengizinkan frontend di origin lain memanggil API (juga berlaku untuk WebSocket).

### `GET /health`
`200` `{"status": "ok"}`.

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

## WebSocket `/ws/notes/:slug[?token=<ws_token>]`

Handshake ditolak `403` bila header `Origin` ada dan host-nya berbeda dari `Host` request serta tidak ada di `ALLOWED_ORIGINS`.
Catatan berpassword wajib menyertakan `token` dari `/verify`.

Close code: `1008` (catatan tidak tersedia atau token salah), `1009` (pesan atau field melebihi batas).
Server menutup koneksi yang diam lebih dari 60 detik (diperbarui oleh pesan masuk atau pong).

Semua pesan teks JSON: `{"type": "...", "payload": {...}, "timestamp": "RFC3339"}`.

| Arah | `type` | `payload` |
| --- | --- | --- |
| Klien → server | `CONTENT_UPDATE` | `{title, content, sender_id}`. Diabaikan untuk akses `VIEW` |
| Server → klien | `INIT_STATE` | `{title, content, version, access_mode, active_users}` |
| Server → klien | `CONTENT_BROADCAST` | `{title, content, sender_id}` ke semua klien selain pengirim |
| Server → klien | `PRESENCE_UPDATE` | `{active_users}` |
| Server → klien | `SYNC_SAVED` | `{version, status: "SAVED"}` setelah flush ke MySQL (debounce 2 detik) |

Protokol ini akan diganti protokol biner Yjs di Phase 3.
