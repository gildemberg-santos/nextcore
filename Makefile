.PHONY: up down dev-api test-api install dev build preview lint lint-fix format format-check typecheck test clean

install:
	npm install

dev:
	npm run dev

build:
	npm run build

preview:
	npm run preview

lint:
	npm run lint

lint-fix:
	npm run lint:fix

format:
	npm run format

format-check:
	npm run format:check

typecheck:
	npm run typecheck

test:
	npm test

clean:
	rm -rf dist

# Admin API (Go + MongoDB). `make up` runs MongoDB and the full site in Docker.
dev-api:
	cd backend && set -a && [ -f ../.env ] && . ../.env; set +a; go run ./cmd/api

test-api:
	cd backend && go test -race ./...

up:
	docker compose up --build -d

down:
	docker compose down
