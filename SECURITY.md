# Security Policy

## Supported Versions

| Version | Supported |
| --- | --- |
| `master` / `>= 0.3.0` | Yes |
| `< 0.3.0` | No |

## Security Model & Known Boundaries

- **Capability URLs:** `edit_slug` and `view_slug` (12-char cryptographic base62) act as bearer tokens. Treat `edit_slug` as the highest privilege credential for a note.
- **Password Protection:** Passwords (8–72 UTF-8 bytes) are stored as bcrypt hashes and protect reading content (`GET`) and WebSocket sync (`ws_token` HMAC-SHA256, 10-minute TTL).
- **Fail-Closed Secret:** When `APP_ENV` is non-development (e.g. `production`), startup aborts unless `WS_TOKEN_SECRET` is at least 32 bytes and not the example default.
- **Device ID (`X-Device-ID`):** Anonymous browser UUID for per-device note listing only — **not authentication**.

## Reporting a Vulnerability

Please **do not** open a public GitHub issue for security vulnerabilities.

Instead, report privately via GitHub Security Advisories (`Security` → `Advisories` → `New draft security advisory`) or email `shadowmaster241099@yahoo.co.id` with:
1. Affected component and file/endpoint.
2. Reproduction steps or proof of concept.
3. Expected impact.

We aim to acknowledge reports within 72 hours and coordinate a fix before public disclosure.
