# GateFlow

**Multi-Tenant API Gateway, Distributed Rate-Limiting & Usage Analytics SaaS**

[![CI](https://github.com/jmukavana/gateflow/actions/workflows/ci.yml/badge.svg)](https://github.com/jmukavana/gateflow/actions/workflows/ci.yml)
![Go 1.27](https://img.shields.io/badge/Go-1.27-00ADD8?logo=go&logoColor=white)
![Laravel Go](https://img.shields.io/badge/Laravel%20Go-v0.1.1-FF2D20?logo=laravel&logoColor=white)
![PostgreSQL 17](https://img.shields.io/badge/PostgreSQL-17-4169E1?logo=postgresql&logoColor=white)
![Redis 7](https://img.shields.io/badge/Redis-7-DC382D?logo=redis&logoColor=white)
![React 19 + Inertia v3](https://img.shields.io/badge/React%2019-Inertia%20v3-61DAFB?logo=react&logoColor=black)
[![License: MIT](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE.md)

GateFlow is a production-oriented, multi-tenant API management platform built with **Laravel for Go**, **Go 1.27**, **PostgreSQL**, **Redis**, and **React + TypeScript + Inertia v3 + Tailwind CSS v4**. It lets engineering teams register upstream APIs, issue scoped client API keys, enforce Redis-backed rate limits and monthly quotas, proxy traffic safely with SSRF and circuit-breaker protections, and monitor real-time consumption through a responsive light/dark dashboard.

---

## Architecture Overview

GateFlow runs as a **modular monolith** with a strict logical separation between its **Control Plane** (tenant administration & dashboard) and **Data Plane** (high-throughput API proxy), designed so the Data Plane can be extracted into a standalone Go service without rewriting management logic.

```mermaid
flowchart LR
    Consumer["API Consumer"] -->|Bearer / X-API-Key| DP["Data Plane (/api/gw/*)"]
    Browser["Dashboard User"] -->|Session + CSRF| CP["Control Plane (Inertia / React)"]

    subgraph GateFlow["GateFlow (Laravel for Go)"]
        DP --> KeyAuth["HMAC Key Auth + Redis Key Cache"]
        KeyAuth --> Scope["Explicit Scope Matcher"]
        Scope --> RL["Redis Lua Rate Limiter"]
        RL --> Quota["Atomic UTC Quota Reservation"]
        Quota --> Proxy["SSRF-Safe Reverse Proxy + Circuit Breaker"]
        Proxy -.->|Async Event| Queue["Redis Queue"]
        CP --> Policies["Org & Project RBAC Policies"]
        Policies --> PG[(PostgreSQL 17)]
        Queue --> Worker["Queue Worker"]
        Worker --> PG
        Worker --> Notify["Email & Signed Webhooks"]
    end

    Proxy -->|Validated Upstream| Upstream["Upstream APIs"]
    GateFlow -->|OTLP / Scrape| Obs["Tempo · Prometheus · Grafana"]
    Notify -->|SMTP| Mailpit["Mailpit / SMTP"]
```

---

## Core Capabilities

- **Multi-Tenant Organizations & RBAC** — Isolated organizations with `owner`, `admin`, `developer`, and `viewer` roles, token-hashed email invitations, active-workspace switching, audit logs, and `404`-masked cross-tenant policies.
- **Projects & Upstream Routing** — Environment-scoped projects (`development`, `staging`, `production`), explicit HTTP method + parameterized path matching (`/payments/{id}` -> `/api/payments/{id}`), configurable timeouts, and bounded retries.
- **Secure API Credentials** — Cryptographic `gf_live_<prefix>_<secret>` and `gf_test_<prefix>_<secret>` keys, constant-time HMAC-SHA256 verification, single-display secret creation, Redis metadata caching with immediate revocation invalidation, overlap rotation, expiration, and granular scopes (`payments:read`, `payments:*`).
- **SSRF-Safe Reverse Proxy** — Connect-time IP validation via `net.Dialer.Control` (blocking loopback, RFC1918/RFC4193 private ranges, link-local/cloud metadata `169.254.169.254`, and unvalidated redirects), header sanitization, streaming responses, and per-host circuit breakers.
- **Distributed Rate Limiting & Monthly Quotas** — Atomic Redis Lua scripts using Redis `TIME` for **Fixed Window**, **Sliding-Window Counter**, and **Token Bucket** policies, standard `X-RateLimit-*` / `Retry-After` headers, fail-closed production defaults, and atomic UTC monthly quota reservations.
- **Asynchronous Usage Analytics** — Non-blocking `jobs.RecordUsageEvent` ingestion with idempotent `ON CONFLICT (event_id)` deduplication, hourly/daily rollups, and PostgreSQL `PERCENTILE_CONT` (`p50`/`p95`/`p99`) queries.
- **Notifications & Signed Webhooks** — Once-per-threshold (`50%`, `80%`, `90%`, `100%`) email alerts, lifecycle emails (`APIKeyCreated`, `APIKeyRevoked`, `APIKeyExpiringSoon`, `UpstreamRepeatedFailures`), and SSRF-safe outbound webhooks with `HMAC-SHA256` signatures, timestamp replay protection, exponential backoff retries, manual retry, and secret rotation.
- **SaaS Dashboard & OpenAPI 3.0** — Light / System / Dark theme with zero-flash persistence, Recharts visualizations, filterable analytics, one-time secret modals, confirmation dialogs, and per-project OpenAPI 3.0.3 JSON export.
- **Observability** — OpenTelemetry tracing with W3C trace propagation, Prometheus `/metrics`, Grafana auto-provisioned dashboards, alert rules, and a `k6` load-test suite.

---

## Quick Start

### Prerequisites
- **Go** `1.27+`
- **Node.js** `22.18+` / `24+`
- **Docker** & **Docker Compose**

### Local Development

```bash
# 1. Start PostgreSQL 17, Redis 7, and Mailpit
make up

# 2. Run database migrations and seed demo plans & workspace
make migrate
make seed

# 3. Build frontend & start server, queue worker, and Vite dev server
npm install
make dev
```

Or run the compiled binary directly:
```bash
make build
./bin/gateflow              # Web Control Plane + Gateway Data Plane (:8000)
./bin/gateflow queue:work   # Background queue worker
./bin/gateflow schedule:work # Recurring scheduled jobs
```

### Default Local Endpoints & Seeded Credentials
| Service | URL | Notes |
| --- | --- | --- |
| **Control Plane & Dashboard** | `http://127.0.0.1:8000/login` | Demo user: `admin@gateflow.dev` / `password123` |
| **Gateway Data Plane** | `http://127.0.0.1:8000/api/gw/{project_slug}/{path}` | Authenticated with `Bearer` or `X-API-Key` |
| **Health & Prometheus Metrics** | `http://127.0.0.1:8000/up` · `/metrics` | Liveness + Prometheus text exposition |
| **Mailpit Web UI** | `http://127.0.0.1:8025` | Local SMTP capture (`:1025`) |
| **Prometheus / Grafana / Tempo** | `:9090` · `:3000` · `:3200` | Start via `make up-all` |

### Sending a Gateway Request

```bash
curl -i "http://127.0.0.1:8000/api/gw/<project-slug>/status" \
  -H "Authorization: Bearer gf_live_<prefix>_<secret>"
```

Response headers include `X-Request-Id`, `X-RateLimit-Limit`, `X-RateLimit-Remaining`, `X-RateLimit-Reset`, and `Retry-After` (on `429`).

---

## Measured Local Load Baseline

Measured via `TestGatewayConcurrentLoadBaseline` against live PostgreSQL 17, Redis 7, and a local HTTP upstream (8 concurrent workers executing full API key verification + Redis key cache + Redis sliding-window rate limit + atomic monthly quota reservation + reverse proxy):

| Metric | Measured Result |
| --- | --- |
| **Throughput** | `1,222.2 req/s` |
| **p50 Latency** | `4.87 ms` |
| **p95 Latency** | `15.69 ms` |
| **p99 Latency** | `17.95 ms` |
| **Error Rate** | `0%` |

---

## Testing & Verification

```bash
make fmt        # Format Go sources (gofmt -w .)
make vet        # Static analysis (go vet ./...)
make test       # Unit, integration, feature & security tests
make test-race  # Full suite with Go race detector (-race)
make check      # TypeScript strict check (tsc --noEmit) & Vite Plus lint
```

---

## Project Layout

```text
gateflow/
├── actions/              # Reusable domain operations (auth, keys, plans, analytics, webhooks)
├── bootstrap/            # Laravel Go app wiring, middleware & shared Inertia props
├── commands/             # Console commands & recurring scheduler (hourly expiring-key checks)
├── database/             # Forward-only PostgreSQL migrations, factories & seeders
├── deploy/               # Prometheus config/alerts, Tempo config, Grafana provisioning & dashboard
├── handlers/             # Thin resource-oriented HTTP & Inertia handlers
├── jobs/                 # Queued background jobs (usage ingestion, webhook delivery, key checks)
├── mails/                # Transactional & alert mailables
├── middleware/           # Active organization context & tenant isolation middleware
├── models/               # Plain Go models & auth.Ability[User] authorization policies
├── resources/            # React + TypeScript + Inertia v3 pages, layouts, components & Tailwind v4 CSS
├── routes/               # Control Plane (web.go) & Data Plane (api.go) route definitions
├── services/             # Gateway reverse proxy, SSRF dialer, circuit breaker, Redis Lua rate limiter & metrics
├── support/billing/      # Payment-provider interface & ManualProvider implementation
└── tests/                # Feature, security, E2E Definition-of-Done & k6 load tests
```

---

## Documentation

- [USER_GUIDE.md](USER_GUIDE.md) — Step-by-step guide to using GateFlow & integrating consumer apps
- [ARCHITECTURE.md](ARCHITECTURE.md) — Modular monolith design, Data Plane lifecycle & ADRs
- [DATABASE.md](DATABASE.md) — Entity-relationship diagram, schema reference & retention policy
- [API.md](API.md) — Data Plane request/response contract, error codes & webhook signature verification
- [SECURITY.md](SECURITY.md) — Security policy, threat model & SSRF/multi-tenant mitigations
- [DEVELOPMENT.md](DEVELOPMENT.md) — Local workflow, Make targets & testing guide
- [DEPLOYMENT.md](DEPLOYMENT.md) — Docker, Linux VPS, cloud containers, backups & rollback runbook
- [CONTRIBUTING.md](CONTRIBUTING.md) — Engineering standards & pull-request checklist
- [CHANGELOG.md](CHANGELOG.md) — Release history

## License

GateFlow is open-sourced under the [MIT License](LICENSE.md).
