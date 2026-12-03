# GateFlow Development Guide

## Prerequisites

- **Go:** 1.27+
- **Node.js:** 22.18+ / 24.11+ / 26+ (via `fnm` or system)
- **Docker & Docker Compose:** For PostgreSQL, Redis, Mailpit, Prometheus, Tempo, and Grafana.

## Quick Start

1. Start infrastructure services:
   ```bash
   make up
   ```
2. Run database migrations:
   ```bash
   make migrate
   ```
3. Start the full development stack (Go server, queue worker, Vite):
   ```bash
   make dev
   ```
   - Control Plane & Data Plane: `http://localhost:8000`
   - Mailpit Web UI: `http://localhost:8025`
   - Prometheus: `http://localhost:9090`
   - Grafana: `http://localhost:3000`

## Common Commands

- `make test` — Run all Go unit and feature tests (`go test ./...`)
- `make test-race` — Run tests with Go race detector (`go test -race ./...`)
- `make vet` — Run `go vet ./...`
- `make fmt` — Format Go code (`gofmt -w .`)
- `make check` — Run TypeScript typecheck (`tsc --noEmit`) and Vite Plus lint/format checks
- `make build` — Build frontend assets and Go binary
