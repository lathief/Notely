# Arsitektur (Phase 0)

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

## Test

| Lapisan | Lokasi | Catatan |
| --- | --- | --- |
| Usecase | `internal/usecase` | Memakai `testutil.MemRepo` |
| HTTP dan WebSocket | `internal/delivery/http` | Server nyata di `127.0.0.1:0`, rate limit, batas ukuran, Origin |
| Repository dan migrasi | `internal/repository/mysql` | Butuh `TEST_MYSQL_DSN`, jika tidak dilewati. CI memakai service container MySQL 8 |
| Frontend | `frontend/src/**/*.test.ts` | Vitest |
