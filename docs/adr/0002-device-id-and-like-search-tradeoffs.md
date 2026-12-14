# ADR-0002: Anonymous Device ID & `LIKE` Search Over InnoDB `FULLTEXT`

- **Status:** Accepted
- **Date:** 2026-12-05 (formalized 2026-12-14)

## Context

Notely's core UX is zero-registration collaboration. Users still need a personal list of recently opened notes, per-device tags, and Indonesian/English substring search without creating accounts.

## Decision

1. **Anonymous Device ID:** Each browser generates a UUIDv4 stored in `localStorage` and sends it via `X-Device-ID`. It is explicitly scoped to note listing/tagging and documented as **not authentication**.
2. **`LIKE '%term%'` scoped per device:** Rather than InnoDB `FULLTEXT` ngram, search filters `device_notes JOIN notes` using `LIKE` per alphanumeric term (1–5 terms, min 2 chars) and skips `content` for password-protected notes.

## Consequences & Trade-offs

- **Positive:** Avoids InnoDB ngram's English stopword bug (which silently drops 2-char tokens like `at`/`an`/`in`, breaking Indonesian words such as `"rapat"` and `"mingguan"` unless `innodb_ft_enable_stopword=OFF` is configured server-wide). Preserves zero-signup UX.
- **Trade-off:** Search scans rows belonging to the requesting device (acceptable for tens to hundreds of notes per device; planned upgrade to dedicated search index / keyset pagination in Phase 2). Losing browser storage hides the list until the exported device UUID/QR is re-imported.
