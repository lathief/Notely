# Skema database

MySQL 8, `utf8mb4` / `utf8mb4_unicode_ci`, engine InnoDB.

## Migrasi

Sumber: `backend/migrations/`, di-embed ke binary (`migrations.FS`) dan dijalankan oleh `mysql.Migrate` di
`backend/internal/repository/mysql/migrate.go` saat backend start. Riwayat tersimpan di tabel `schema_migrations`.

| Versi | File | Isi |
| --- | --- | --- |
| 1 | `000001_create_notes_table` | Tabel `notes`. Down: `DROP TABLE IF EXISTS notes` |

Aturan: satu statement per file, selalu sertakan file `.down.sql`. Migrasi 1 memakai `CREATE TABLE IF NOT EXISTS`,
jadi database lama yang dibuat lewat `docker-entrypoint-initdb.d` (tanpa `schema_migrations`) tetap bisa dimigrasi.
Beberapa instance yang start bersamaan aman karena golang-migrate memakai `GET_LOCK`.

## Tabel `notes`

| Kolom | Tipe | Catatan |
| --- | --- | --- |
| `id` | `CHAR(36)` PK | UUID |
| `edit_slug` | `VARCHAR(32)` UNIQUE | 12 karakter acak, berfungsi sebagai bearer token edit |
| `view_slug` | `VARCHAR(32)` UNIQUE | 12 karakter acak, hanya baca |
| `title` | `VARCHAR(255)` | Default `Untitled Note`. Dibatasi 255 karakter oleh aplikasi |
| `content` | `LONGTEXT` | Dibatasi 1 MiB oleh aplikasi |
| `version` | `INT UNSIGNED` | Optimistic locking, naik 1 per flush |
| `password_hash` | `VARCHAR(255)` NULL | bcrypt |
| `expires_at` | `TIMESTAMP` NULL | Dihapus worker tiap 15 menit |
| `last_edited_at`, `created_at`, `updated_at` | `TIMESTAMP` | |

Indeks: `edit_slug`, `view_slug`, `expires_at`.
