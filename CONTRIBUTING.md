# Contributing to Notely

Thank you for your interest in contributing to Notely.

## Development Workflow

1. Create a feature or fix branch from `master` (e.g. `feat/<topic>` or `fix/<topic>`).
2. Keep commits small, focused, and descriptive (Conventional Commits style: `feat(...)`, `fix(...)`, `chore(...)`, `docs(...)`, `test(...)`).
3. Add or update unit/integration tests for every behavior change or bug fix.
4. Keep documentation (`README.md`, `docs/API.md`, `docs/DATABASE.md`, `CHANGELOG.md`) synchronized with code changes.

## Local Verification Checklist

Before opening a Pull Request, run:

```bash
# Backend
cd backend
test -z "$(gofmt -l .)"
go vet ./...
go test -race -count=1 ./...

# Frontend
cd frontend
npx tsc --noEmit
npx vitest run
npm run build
```

Or use `make test` and `make lint` from the repository root.
