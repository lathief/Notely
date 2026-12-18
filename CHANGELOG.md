# Changelog

All notable changes to Notely are documented in this file.
Format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and [Semantic Versioning](https://semver.org/).

## [Unreleased]

### Added (Phase 1 — Room Integrity, Graceful Shutdown & WS/CI Security)
- **Unified Session Coordination & Flush Recovery (C-1):** Added `usecase.NoteSessionService` coordinating HTTP `PUT` (`SaveFromHTTP`) and WebSocket flushes (`SaveWithRebase` on `ErrVersionConflict`); retained rooms with exponential-backoff retry when final `Unregister` flush hits transient DB errors; synced HTTP saves to live WS clients.
- **Unified Error Envelope (M-8):** Added central `fiber.Config.ErrorHandler` returning structured JSON `{"error":{"code","message"}}` across all routes (including 404/413/429/500), fixed `PUT` so DB errors return `500 INTERNAL_ERROR` instead of `403`, and updated frontend `api/client.ts`.
- **True Graceful Shutdown (H-1):** Coordinated worker, HTTP server, and shutdown with `signal.NotifyContext` + `errgroup`, flushing all dirty rooms and closing WS clients (`1001`) via `Hub.Shutdown(ctx)`, `app.ShutdownWithTimeout(15s)`, and `db.Close()`.
- **WS Heartbeat, Room Expiry & Client Offline Queue (H-2, M-10):** Added 25s server ping/pong heartbeat, room `expires_at` timer closing expired sessions (`1001`), and client-side pending edit queue in `useCollabNote.ts` so edits typed during reconnect are preserved and flushed after `INIT_STATE`.
- **WS DoS Guards, Split Rate Limits, Lockout & Token Revocation (H-6, M-3, M-4, M-12):** Added per-connection WS token bucket (10 msg/s, burst 20), per-IP (`20`) and per-room (`50`) WS connection caps, JSON marshaling outside `Room.mu`, Fiber HTTP timeouts, split REST read (`120`/min) vs write (`30`/min) limiters, `TRUSTED_PROXIES`, per-slug exponential `/verify` lockout, and password-hash-version-bound `ws_token` delivered via `Sec-WebSocket-Protocol` (or first `AUTH` message) with immediate disconnect on password change.
- **Dependency Upgrades, WS/Worker Tests & Supply-Chain CI (H-5, H-8, M-9):** Upgraded `fasthttp@v1.70.0`, `golang.org/x/net@v0.64.0`, `brotli@v1.2.7`, `klauspost/compress@v1.20.2`, and `react-router-dom@7` (0 vulnerabilities in `govulncheck` & `npm audit --omit=dev`); expanded tests (`delivery/ws` 87.9%, `worker` 91.7%, 83 Go tests, 155 Vitest tests); added `golangci-lint`, `govulncheck`, `npm audit`, Trivy, Syft SPDX SBOM, Cosign keyless signing, Buildx GHA cache, `concurrency`, `permissions: contents: read`, and coverage gates to `.github/workflows/ci.yml`.

### Security (Phase 0 — Quick Wins & Container Hardening)
- **Fail-closed `WS_TOKEN_SECRET` (C-2):** Backend now aborts startup when `APP_ENV` is non-development (e.g. `production`) and `WS_TOKEN_SECRET` is empty, shorter than 32 bytes, or matches the example default. Removed hardcoded default secret from `docker-compose.yml` and `.env.example`.
- **Strict Settings Validation (M-5):** Bounded `ttl_hours` to `0` (clear) or `1..8760` (1 year) to prevent `time.Duration` overflow and 2038 `TIMESTAMP` bounds; validated password length (`8..72` UTF-8 bytes) before bcrypt to return `400 Bad Request` instead of `500`.
- **Pure Base62 Slugs (M-11):** Replaced base64url replacement with rejection-sampled base62 (`0-9A-Za-z`) over `crypto/rand`.
- **Nginx & Container Hardening (H-7, M-1, M-2):**
  - Added security headers (`Content-Security-Policy`, `X-Content-Type-Options`, `X-Frame-Options`, `Referrer-Policy`, `Permissions-Policy`), raised `client_max_body_size 3m`, and configured query-less `no_query` access logging so `ws_token` never leaks into nginx logs.
  - Moved inline theme initialization script to `/theme-init.js` for strict `script-src 'self'`.
  - Switched backend container to `gcr.io/distroless/static-debian12:nonroot` (`USER 65532:65532`) with built-in `-healthcheck`.
  - Switched frontend container to `npm ci` + `nginxinc/nginx-unprivileged:1.27-alpine` with `HEALTHCHECK`.
  - Switched Docker Compose backend DSN from `root` to dedicated `MYSQL_USER`/`MYSQL_PASSWORD`, added `condition: service_healthy`, `read_only: true`, `cap_drop: [ALL]`, and `no-new-privileges:true`.

### Documentation & Repository Hygiene
- Added `LICENSE` (MIT), `SECURITY.md`, `CONTRIBUTING.md`, `Makefile`, `.mailmap`, `CHANGELOG.md`, `README.en.md`, and ADRs in `docs/adr/`.
- Rewrote `README.md` with CI/License badges, Mermaid architecture diagram, verified metrics, 1-command Quick Start, `curl` examples, and honest Roadmap.

## [0.3.0] - 2026-12-05

### Added
- Per-device note list (`X-Device-ID`), tags (atomic 10-tag limit via `SELECT ... FOR UPDATE`), full-content/title search with highlighted snippets, device code export/import + SVG QR code, and 7-scenario Playwright E2E suite in CI.
- Startup MySQL connection retry (30 attempts × 2s) and configurable `API_RATE_LIMIT`.

## [0.2.0] - 2026-12-05

### Added
- CodeMirror 6 editor with lazy language highlighting, Markdown formatting toolbar & shortcuts, task-list preview, and system/light/dark theme without flash.

## [0.1.0] - 2026-12-04

### Added
- Core collaborative notepad (Go Fiber + WebSocket + MySQL + React/Tailwind), embedded `golang-migrate` migrations, payload size limits, rate limiting, WebSocket Origin checks, structured JSON logging, and GitHub Actions CI.
