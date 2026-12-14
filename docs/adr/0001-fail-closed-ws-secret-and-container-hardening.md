# ADR-0001: Fail-Closed `WS_TOKEN_SECRET` & Non-Root Container Hardening

- **Status:** Accepted
- **Date:** 2026-12-14

## Context

An internal security review identified three high-impact operational risks:
1. `docker-compose.yml` fell back to a public hardcoded `WS_TOKEN_SECRET` (`dev-only-ganti-di-produksi`), enabling anyone with a view slug to forge valid HMAC `ws_token` values and read password-protected notes via WebSocket.
2. Backend and frontend containers ran as `root` without `HEALTHCHECK`, `cap_drop`, or `read_only`, and backend connected to MySQL as `root`.
3. Default nginx access logs included `$request` (with query string), leaking `ws_token` from `/ws/notes/:slug?token=...`, and default `client_max_body_size` (1 MiB) conflicted with the API's 2 MiB + 4 KiB payload allowance.

## Decision

1. **Fail-closed secret validation:** `wstoken.NewSignerFromEnv` rejects startup with a fatal error whenever `APP_ENV` is non-development and `WS_TOKEN_SECRET` is empty, shorter than 32 bytes, or equals `dev-only-ganti-di-produksi`. Development mode generates a random 32-byte key per process when unset.
2. **Distroless & unprivileged containers:** Backend builds to `gcr.io/distroless/static-debian12:nonroot` (`USER 65532:65532`) with a built-in `-healthcheck` flag so no shell or `curl` is needed. Frontend uses `npm ci` and `nginxinc/nginx-unprivileged:1.27-alpine` on port `8080`.
3. **Least-privilege Compose & hardened Nginx:** Docker Compose uses a database-scoped `MYSQL_USER`/`MYSQL_PASSWORD` instead of `root`, enables `read_only: true`, `cap_drop: [ALL]`, `no-new-privileges:true`, and `depends_on: condition: service_healthy`. Nginx adds strict CSP (`script-src 'self'` via external `/theme-init.js`), standard security headers, `client_max_body_size 3m`, and a `no_query` log format using `$uri`.

## Consequences & Trade-offs

- **Positive:** Eliminates trivial password bypass on default deployments, prevents token leakage in nginx logs, and reduces container blast radius.
- **Trade-off:** Multi-replica production deployments must explicitly inject a shared >=32-byte `WS_TOKEN_SECRET`. Because embedded `golang-migrate` runs DDL on startup, `MYSQL_USER` still requires DDL privileges on `MYSQL_DATABASE` (scoped to that single database, not global `root`).
