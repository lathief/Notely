# Arsitektur (sampai Phase 1)

```mermaid
flowchart LR
  B[Browser React + TS] -- "/api, /ws" --> N[nginx]
  N -- "X-Real-IP, Host" --> A[Fiber app]
  subgraph Backend Go
    A --> MW[accessLog slog, CORS, limiter, Origin check WS]
    MW --> H[delivery/http handler]
    MW --> W[delivery/ws Hub + Room]
    H --> U[usecase]
    W --> U
    U --> D[domain]
    U --> R[repository/mysql]
    WK[worker cleanup] --> R
    MIG[Migrate saat start] --> DB
  end
  R --> DB[(MySQL)]
```

- `delivery/http/app.go` merakit aplikasi (`NewApp`): batas body, `ProxyHeader`, log akses, CORS (hanya untuk `ALLOWED_ORIGINS`), rate limit.
- Validasi ukuran ada di `domain.ValidateNoteInput`, dipakai oleh `usecase.SaveContent` dan oleh reader WebSocket.
- Handler WebSocket menunggu goroutine penulis selesai sebelum return, karena Fiber mengembalikan `Conn` ke pool saat handler return.
- Log: JSON ke stdout (`log/slog`). Log akses memakai path tanpa query string agar token WS tidak tercatat.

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
| Usecase | `internal/usecase` | Memakai `testutil.MemRepo` |
| HTTP dan WebSocket | `internal/delivery/http` | Server nyata di `127.0.0.1:0`, rate limit, batas ukuran, Origin |
| Repository dan migrasi | `internal/repository/mysql` | Butuh `TEST_MYSQL_DSN`, jika tidak dilewati. CI memakai service container MySQL 8 |
| Frontend, logika murni | `frontend/src/lib/*.test.ts`, `src/api/*.test.ts` | Vitest, environment Node |
| Frontend, hook dan komponen | `frontend/src/**/*.test.tsx` | Vitest + Testing Library, `// @vitest-environment jsdom`. `src/test/setup.ts` men-stub pengukuran teks untuk CodeMirror |
