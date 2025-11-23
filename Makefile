DB_URL ?= postgres://postgres:postgres@localhost:5432/pinayconnect?sslmode=disable

.PHONY: run dev migrate-up migrate-down fmt

run:
	cd backend && go run ./cmd/server

dev:
	cd frontend && npm run dev

migrate-up:
	psql "$(DB_URL)" -f backend/internal/db/migrations/0001_init.sql

migrate-down:
	@echo "Implement down migrations as needed" && exit 1

fmt:
	cd backend && gofmt -w ./internal ./cmd || true
