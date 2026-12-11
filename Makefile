.PHONY: help setup dev-backend dev-frontend build test deploy clean

BINARY_OUT := dist/sorak

help:
	@echo "SorakLive — Laravel Go (v0.3.0) + Svelte 5 Single-Binary Event Ticketing"
	@echo "  make setup         - Siapkan .env, migrasi SQLite, dan seed data demo"
	@echo "  make dev-backend   - Jalankan backend Laravel Go (port 8000)"
	@echo "  make dev-frontend  - Jalankan frontend Svelte Vite HMR (port 5173)"
	@echo "  make build         - Build Svelte -> embed ke Laravel Go -> 1 binary ($(BINARY_OUT))"
	@echo "  make test          - Jalankan svelte-check dan Go integration tests"
	@echo "  make deploy        - Build & deploy via SSH + PM2 (pakai .env.deploy.local)"

setup:
	@test -f backend/.env || cp backend/.env.example backend/.env
	@grep -q '^APP_KEY=base64:' backend/.env || (cd backend && go run . key:generate)
	cd backend && go run . migrate --force && go run . db:seed --force

dev-backend:
	cd backend && go run . serve

dev-frontend:
	cd frontend && npm run dev

build-frontend:
	@rm -rf backend/webdist/dist/assets
	cd frontend && npm run build
	@touch backend/webdist/dist/.gitkeep

build: build-frontend
	@mkdir -p dist
	cd backend && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o ../$(BINARY_OUT) .
	@echo "Single binary ready at $(BINARY_OUT)"

test:
	cd frontend && npm run check
	cd backend && go test -v ./...

deploy:
	./scripts/deploy.sh

clean:
	rm -rf dist
