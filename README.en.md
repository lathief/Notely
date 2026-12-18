# Notely

[![CI](https://github.com/lathief/Notely/actions/workflows/ci.yml/badge.svg)](https://github.com/lathief/Notely/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white)](backend/go.mod)
[![React](https://img.shields.io/badge/React-18%20%2B%20TypeScript-61DAFB?logo=react&logoColor=black)](frontend/package.json)

> **Language:** English · [Bahasa Indonesia (full guide)](README.md)

Notely is a **zero-registration real-time collaborative notepad** built with **Go (Fiber + WebSocket)**, **MySQL 8**, and **React + TypeScript + CodeMirror 6**. Open a link, start writing, and share separate edit (`/e/:slug`) or read-only (`/v/:slug`) capability URLs with optional password protection, auto-expiration, per-device note lists, atomic tags, and search.

## Architecture

```mermaid
flowchart LR
  Browser["Browser (React + TS + CodeMirror 6)"] -- "/api/v1/*, /ws/notes/:slug" --> Nginx["Nginx Unprivileged (:8080)<br/>CSP + Security Headers + Query-less Log"]
  Nginx -- "X-Real-IP, Host" --> Fiber["Go Fiber API (Distroless Non-Root :8080)"]
  subgraph Backend["Go Backend (Clean Architecture)"]
    Fiber --> MW["Middleware: slog JSON, CORS, Rate Limit, X-Device-ID, WS Origin"]
    MW --> Handler["delivery/http: NoteHandler, DeviceHandler, WS Upgrade"]
    Handler --> Hub["delivery/ws: Hub & Room (RAM state, 2s debounce flush)"]
    Handler --> UC["usecase: NoteUsecase, DeviceUsecase"]
    Hub --> UC
    UC --> Domain["domain: Entities, Validation, Repository Interfaces"]
    UC --> Repo["repository/mysql: NoteRepo, DeviceNoteRepo"]
    Worker["worker: Cleanup Expired (15m)"] --> Repo
    Migrate["golang-migrate (embedded)"] --> MySQL
  end
  Repo --> MySQL[("MySQL 8.0<br/>(dedicated app user)")]
```

## Verified Engineering Metrics

| Metric | Measured Value | Notes |
| --- | --- | --- |
| Backend Go tests | **83 test functions** | `go test -race -count=1 ./...` |
| Backend coverage (unit/HTTP/WS, no MySQL) | **59.1%** | `ws` **87.9%** · `worker` **91.7%** · `http` 87.0% · `slug` 92.9% · `wstoken` 89.4% (`mysql` runs in CI) |
| Frontend Vitest suite | **155 tests** (22 files) | `npx tsc --noEmit` & `npx vitest run` |
| Vulnerability scans (`govulncheck` / `npm audit --omit=dev`) | **0 vulnerabilities** | Clean production Go & npm dependency trees |
| Playwright E2E suite | **7 full-stack scenarios** | Runs against nginx + Go + MySQL in CI |
| API surface | **12 endpoints** | 10 REST + `GET /health` + 1 WebSocket |
| ADRs | **3** | [docs/adr/](docs/adr/) |

## Quick Start

```bash
cp .env.example .env          # optional for local dev; set WS_TOKEN_SECRET in production
docker compose up -d --wait   # or: make up
```

- Web UI: `http://localhost:3000`
- Direct API (loopback only): `http://127.0.0.1:8080/api/v1/notes`

## Key Security & Reliability Controls

- **Fail-closed WebSocket secret:** Startup aborts in non-development (`APP_ENV=production`) if `WS_TOKEN_SECRET` is empty, `< 32` bytes, or equals the example default.
- **Strict input validation:** `ttl_hours` bounded to `0` or `1..8760` hours; passwords validated to `8..72` UTF-8 bytes before bcrypt; 12-char pure base62 slugs via rejection-sampled `crypto/rand`; 255-rune title & 1 MiB content limits.
- **Hardened containers & reverse proxy:** Distroless non-root backend (`USER 65532:65532`) with built-in `-healthcheck`, `nginxinc/nginx-unprivileged` with strict CSP (`script-src 'self'`), security headers, query-less access logging (no `ws_token` leakage), dedicated MySQL app user, `read_only: true`, and `cap_drop: [ALL]`.

## Roadmap

- **Phase 0 (Done):** Fail-closed secrets, strict validation, non-root containers, Nginx hardening, ADRs & governance.
- **Phase 1 (Done):** `NoteSessionService` version-conflict rebase & backoff flush recovery, unified JSON error envelope, graceful shutdown (`Hub.Shutdown` + `errgroup` + `db.Close`), WS heartbeat/DoS guards/token revocation via `Sec-WebSocket-Protocol`, dependency upgrades (0 prod vulns), and supply-chain CI (`golangci-lint`, `govulncheck`, Trivy, Syft SBOM, Cosign, coverage gates).
- **Phase 2 (Planned):** `/ready`, Prometheus `/metrics`, OpenTelemetry, keyset pagination, OpenAPI 3.1, `k6` benchmarks.
- **Phase 3 (Planned):** Redis Pub/Sub multi-replica backplane, data retention & leader-locked cleanup, `testcontainers-go`.
- **Phase 4 (Planned):** Yjs CRDT real-time collaboration & note version history (diff + restore).

See [docs/API.md](docs/API.md), [docs/DATABASE.md](docs/DATABASE.md), [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md), [SECURITY.md](SECURITY.md), and [CHANGELOG.md](CHANGELOG.md).
