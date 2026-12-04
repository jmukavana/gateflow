# GateFlow Development Guide

## Prerequisites
- **Go:** `1.27+`
- **Node.js:** `22.18+` / `24+` / `26+`
- **Docker & Docker Compose:** For PostgreSQL 17, Redis 7, Mailpit, Prometheus, Tempo, and Grafana

## Local Setup

```bash
# 1. Start PostgreSQL (127.0.0.1:5433), Redis (127.0.0.1:6380), and Mailpit (127.0.0.1:8025)
make up

# 2. Install frontend packages
npm install

# 3. Apply migrations and seed default plans (Free/Pro/Enterprise) + demo workspace
make migrate
make seed

# 4. Run full dev loop (Air hot-reload server + queue worker + Vite)
make dev
```

Seeded demo login: `admin@gateflow.dev` / `password123`.

## Common Commands

| Command | Description |
| --- | --- |
| `make up` | Start PostgreSQL, Redis, and Mailpit |
| `make up-all` | Start infrastructure + Prometheus, Tempo, and Grafana |
| `make down` | Stop Docker Compose services |
| `make migrate` | Run pending forward-only migrations |
| `make migrate-fresh` | Drop & recreate local schema |
| `make seed` | Seed plans and demo workspace |
| `make test` | Run all unit, integration, and feature tests |
| `make test-race` | Run full test suite with Go race detector (`-race`) |
| `make vet` | Run `go vet ./...` |
| `make fmt` | Format Go files (`gofmt -w .`) |
| `make check` | Run TypeScript typecheck (`tsc --noEmit`) and Vite Plus lint |
| `make build` | Build production frontend assets and Go binary (`bin/gateflow`) |

## Load Testing

Run the Go concurrent load baseline test directly:
```bash
go test -v -count=1 ./tests/feature -run TestGatewayConcurrentLoadBaseline
```

Or run the `k6` script against a running server:
```bash
k6 run -e GATEFLOW_URL=http://127.0.0.1:8000 -e PROJECT_SLUG=<slug> -e API_KEY=<key> tests/load/gateway.js
```
