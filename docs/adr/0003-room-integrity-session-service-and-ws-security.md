# ADR-0003: Unified `NoteSessionService`, Room Flush Recovery & WebSocket/CI Hardening

- **Status:** Accepted
- **Date:** 2026-12-18

## Context

The forensic audit surfaced critical reliability and security risks in the real-time editing path and delivery pipeline:
1. **Silent data loss (C-1):** HTTP `PUT /notes/:edit_slug` bypassed live WebSocket rooms, bumping DB `version` and causing subsequent `Room.FlushToDB` calls to fail indefinitely with `ErrVersionConflict`. When the last WS client left, `Unregister` still evicted the room on flush error, dropping dirty edits.
2. **Abrupt shutdown & reconnect loss (H-1, H-2):** `SIGTERM` skipped flushing pending debounce timers and closing DB pools; idle WS connections were cut after 60s with no server ping, and client edits during reconnect were dropped/overwritten by `INIT_STATE`.
3. **WS DoS & token leakage (H-6, M-3, M-4, M-12):** Unbounded WS connections/message rates, JSON marshaling inside `Room.mu`, `ws_token` passed via URL query string without revocation on password change, single 60 rpm limit shared across GET/write, and unverified `ProxyHeader`.
4. **Supply-chain gaps (H-5, H-8):** Reachable vulnerability in `brotli` (`GO-2026-6888`), vulnerable `fasthttp`/`x/net`/`react-router-dom`, `0%` direct unit coverage on `delivery/ws` and `worker`, and no vuln scan/SBOM/Cosign in CI.

## Decision

1. **Unified session coordinator (`usecase.NoteSessionService`):** Keeps Clean Architecture boundaries (`usecase` exposes `SessionObserver`, `ws.Hub` registers as observer). HTTP `PUT` calls `SaveFromHTTP` (strict optimistic lock + broadcasts to live room); WS `FlushToDB` calls `SaveWithRebase` (reloads latest DB version up to 3 attempts on conflict). Failed final `Unregister` flushes retain the room and retry with exponential backoff up to `maxFlushRetries`.
2. **Graceful lifecycle:** `cmd/api/main.go` coordinates worker, server, and shutdown via `signal.NotifyContext` + `errgroup`, calling `Hub.Shutdown(ctx)` (stop timers, flush dirty rooms, close WS `1001`), `app.ShutdownWithTimeout(15s)`, and `db.Close()`.
3. **WS & REST hardening:** Added 25s server ping heartbeat, room expiry timer (`1001`), frontend offline pending queue, per-connection token-bucket rate limiter (10 msg/s, burst 20), per-IP (`20`) and per-room (`50`) WS connection caps, JSON marshaling outside `Room.mu`, Fiber HTTP timeouts, split REST read (`120` rpm) / write (`30` rpm) limiters, `TrustedProxies`, per-slug exponential `/verify` lockout, password-hash-version-bound `ws_token` delivered via `Sec-WebSocket-Protocol` (or first `AUTH` message), and unified structured JSON error envelope `{"error":{"code","message"}}`.
4. **Supply-chain CI:** Upgraded Go/npm deps to 0 known production vulnerabilities (`govulncheck` + `npm audit --omit=dev`), raised `delivery/ws` coverage to `87.9%` and `worker` to `91.7%`, and added `permissions: contents: read`, `concurrency`, `golangci-lint`, `govulncheck`, `npm audit`, Trivy, Syft SPDX SBOM, Cosign keyless signing, Buildx GHA cache, and coverage gates in `.github/workflows/ci.yml`.

## Consequences & Trade-offs

- **Positive:** Eliminates silent edit loss across HTTP/WS/SIGTERM/reconnect paths, closes DoS/token-revocation surfaces, and enforces automated security/coverage gates in CI.
- **Trade-off:** Conflict resolution between concurrent editors remains last-write-wins at document level until Yjs CRDT is implemented in Phase 4, and WS/lockout/rate-limit state remains in-memory per replica until Redis backplane arrives in Phase 3.
