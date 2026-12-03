.PHONY: up down ps logs migrate seed test test-race vet fmt check build dev

up:
	docker compose up -d postgres redis mailpit

up-all:
	docker compose up -d

down:
	docker compose down

ps:
	docker compose ps

logs:
	docker compose logs -f

migrate:
	go run . migrate

migrate-fresh:
	go run . migrate:fresh

seed:
	go run . db:seed

test:
	go test ./...

test-race:
	go test -race ./...

vet:
	go vet ./...

fmt:
	gofmt -w .

check:
	npm run types:check && npm run check

build:
	npm run build && go build -o bin/gateflow .

dev:
	npm run dev
