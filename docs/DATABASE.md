# Skema database

MySQL 8, `utf8mb4` / `utf8mb4_unicode_ci`, engine InnoDB.

## Migrasi

Sumber: `backend/migrations/`, di-embed ke binary (`migrations.FS`) dan dijalankan oleh `mysql.Migrate` di
`backend/internal/repository/mysql/migrate.go` saat backend start. Riwayat tersimpan di tabel `schema_migrations`.

| Versi | File | Isi |
| --- | --- | --- |
| 1 | `000001_create_notes_table` | Tabel `notes`. Down: `DROP TABLE IF EXISTS notes` |
| 2 | `000002_create_device_notes` | Tabel `device_notes` (relasi perangkat dan catatan) |
| 3 | `000003_create_device_note_tags` | Tabel `device_note_tags` |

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

## Tabel `device_notes`

Catatan yang pernah dibuat atau dibuka sebuah perangkat. `device_id` adalah UUID acak dari browser (bukan akun).

| Kolom | Tipe | Catatan |
| --- | --- | --- |
| `device_id` | `CHAR(36)` | PK bagian 1. UUID huruf kecil |
| `note_id` | `CHAR(36)` | PK bagian 2. FK ke `notes.id`, `ON DELETE CASCADE` (catatan kedaluwarsa yang dihapus worker ikut melepas relasinya) |
| `role` | `ENUM('EDIT','VIEW')` | `EDIT` tidak pernah diturunkan menjadi `VIEW`. Menentukan slug yang ditampilkan di daftar |
| `last_opened_at` | `TIMESTAMP(3)` | Diperbarui setiap catatan dibuka. Dasar pengurutan daftar. Presisi milidetik agar catatan yang dibuka dalam detik yang sama tetap berurutan |
| `created_at` | `TIMESTAMP(3)` | |

Indeks: `(device_id, last_opened_at)`. Pencatatan memakai `INSERT ... AS new ON DUPLICATE KEY UPDATE` (MySQL 8.0.19+).

## Tabel `device_note_tags`

Tag bersifat pribadi per perangkat. Maksimum 10 tag per catatan, 32 karakter per tag. Batas jumlah ditegakkan atomik di
repository: `AddTag` membuka transaksi, mengunci baris `device_notes` yang bersangkutan (`SELECT ... FOR UPDATE`), menghitung
tag, lalu menyisipkan, sehingga permintaan paralel untuk catatan yang sama berjalan bergantian.

| Kolom | Tipe | Catatan |
| --- | --- | --- |
| `device_id`, `note_id` | `CHAR(36)` | FK gabungan ke `device_notes`, `ON DELETE CASCADE`: melepas catatan dari daftar menghapus tag-nya |
| `tag` | `VARCHAR(32)` | Huruf kecil. PK `(device_id, note_id, tag)` membuat penambahan idempoten |
| `created_at` | `TIMESTAMP` | |

Indeks: `(device_id, tag)` untuk filter dan hitungan per tag.

## Pencarian

Pencarian (`q`) memakai `LIKE '%istilah%'` pada `notes.title` dan `notes.content`, hanya untuk baris `device_notes` milik
perangkat yang meminta. Tidak ada indeks FULLTEXT.

Keputusan: FULLTEXT ngram InnoDB sempat dicoba dan ditolak. Stopword bawaannya (daftar bahasa Inggris) ikut membuang token
2 karakter seperti `at`, `an`, `in`, `on`, `or`, sehingga kata Indonesia seperti "rapat" dan "mingguan" tidak ketemu, dan
frasa panjang yang berakhiran token valid menghasilkan kecocokan palsu. Perbaikannya butuh
`innodb_ft_enable_stopword=OFF` di server sebelum indeks dibuat, dan tanpa itu hasilnya salah secara diam-diam. Test
`TestDeviceNoteSearch` memuat kata-kata tersebut sebagai regresi.

Konsekuensi: pencarian memindai catatan milik satu perangkat (bukan seluruh tabel), cukup untuk puluhan hingga ratusan
catatan per perangkat. Bila melambat, migrasi ke FULLTEXT dengan `innodb_ft_enable_stopword=OFF` dan verifikasi `LIKE`.
Istilah pencarian hanya berisi huruf dan angka (`domain.SearchTerms`), jadi tidak ada karakter `%` atau `_` yang perlu di-escape.
