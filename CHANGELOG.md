# Changelog

All notable changes to Notely are documented in this file.
Format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and [Semantic Versioning](https://semver.org/).

## [Unreleased]

### Security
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
