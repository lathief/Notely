.PHONY: up down logs lint test test-backend test-frontend build e2e

up:
	docker compose up --build -d --wait

down:
	docker compose down -v

logs:
	docker compose logs -f --tail=100

lint:
	cd backend && test -z "$$(gofmt -l .)" && go vet ./...
	cd frontend && npx tsc --noEmit

test-backend:
	cd backend && go test -race -count=1 ./...

test-frontend:
	cd frontend && npx vitest run

test: test-backend test-frontend

build:
	cd backend && go build -o /dev/null ./cmd/api
	cd frontend && npm run build

e2e:
	CREATE_RATE_LIMIT=1000 API_RATE_LIMIT=1000 docker compose up --build -d --wait
	cd frontend && npm run e2e
