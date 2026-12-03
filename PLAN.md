# GateFlow — Multi-Tenant API Gateway & Rate-Limiting SaaS

**Implementation & Architecture Plan**
**Framework:** `go.laravel.com v0.1.1` (Go 1.27, PostgreSQL via `pgx/v5`, Redis via `go-redis/v9`, OpenTelemetry `v1.47.0`, Inertia v3 + React 19 + TypeScript + Tailwind CSS v4)

---

## 1. Environment & Framework Verification Summary

Inspected the bootstrapped starter template at `gateflow/`:
- **Go:** `go1.27.4 linux/amd64`, `go.laravel.com v0.1.1`
- **Frontend:** React 19, `@inertiajs/react ^3.8.0`, Tailwind CSS v4, TypeScript 5.9, `vite-plus` (`npm run types:check`, `npm run check`, `npm run build`)
- **Starter Layout & Conventions:**
  - `bootstrap/app.go` wires `Routes` (`Web`, `API`, `Channels`, `Health`), `Middleware`, `Drivers` (`postgres.Driver`), `Migrations`, `Seeders`, `Commands`, `Schedule`, `Listeners`, `Jobs`, and `Services`.
  - `handlers/<resource>/` holds lean CRUD handlers (`Index`, `Create`, `Store`, `Show`, `Edit`, `Update`, `Destroy`) with typed `r.Validate[T]()` / `r.Query[T]()` structs.
  - `actions/` holds reusable multi-step domain operations taking `context.Context` first.
  - `models/` holds plain Go structs (no embedded base type), `model` relationship tags, and `auth.Ability[User]` policy functions.
  - `database/migrations/` uses forward-only `schema.Create` / `schema.Table` functions registered in `migrations.All` (plus framework helpers `cache.CreateTables`, `session.CreateTable`, `queue.CreateTables`).
  - `tests/feature/` uses `tests.New(t)` with `laraveltest.RefreshDatabase` and subsystem fakes (`queuetest`, `mailtest`, `eventtest`, `httpclienttest`).
- **Local Dependencies Status:** Docker `29.10.1` is available; PostgreSQL (`127.0.0.1:5432`) and Redis are not yet running (will be provisioned via `docker-compose.yml` in Phase 0).

---

## 2. System Architecture

GateFlow runs as a **modular monolith** in a single Laravel Go codebase with two logically separated planes:

```mermaid
flowchart LR
    Client["API Consumer"] -->|HTTPS + API Key| DP["Data Plane (/gw/*)"]
    Browser["Dashboard User"] -->|Session + CSRF| CP["Control Plane (Web / Inertia)"]

    subgraph App["GateFlow (Laravel Go)"]
        DP --> Auth["Key Auth & Scope Check"]
        Auth --> RL["Redis Rate Limiter (Lua)"]
        RL --> Quota["Atomic Quota Reservation"]
        Quota --> Proxy["SSRF-Safe Reverse Proxy + CB"]
        Proxy -->|Async Event| Queue["Queue (Redis/DB)"]
        CP --> Policies["Org/Project Policies"]
        Policies --> PG[(PostgreSQL)]
        Queue --> Worker["Queue Worker"]
        Worker --> PG
        Worker --> Alerts["Email & Webhooks (HMAC)"]
    end

    Proxy -->|Validated Upstream| Upstream["Upstream Services"]
    App -->|OTLP| Obs["Tempo / Prometheus / Grafana"]
    Alerts -->|SMTP| Mailpit["Mailpit / SMTP"]
```

### Key Architectural Decisions

1. **Data Plane Isolation (`/gw/{project_slug}/*`):**
   - Mounted as a dedicated route group in `routes/api.go` (or custom `http.Handler` mounted on `/gw/`) **without** browser session/CSRF middleware, using a dedicated `gateway` service package (`services/gateway/`) so it can be extracted into a standalone Go binary later without rewriting Control Plane logic.
2. **Distributed Rate Limiting & Quotas via Redis Lua Scripts:**
   - Fixed window, sliding-window counter, and token bucket algorithms implemented as atomic Redis Lua scripts using Redis `TIME` as the authoritative clock.
   - Monthly quotas use atomic Redis reservation (`HINCRBY` / Lua check-and-reserve against `billing_period` UTC key) backed by PostgreSQL `monthly_quotas` and `quota_reservations` for durability and historical audit.
   - Configurable Redis failure policy (`FAIL_CLOSED` by default in production).
3. **SSRF-Safe Reverse Proxy:**
   - Custom `net.Dialer` `Control` hook that resolves DNS, rejects loopback (`127.0.0.0/8`, `::1`), private (`10.0.0.0/8`, `172.16.0.0/12`, `192.168.0.0/16`, `fc00::/7`), link-local/cloud metadata (`169.254.0.0/16`, `fe80::/10`), and multicast ranges **at connect time** (preventing DNS rebinding), and disables or re-validates redirects.
   - Per-upstream circuit breaker, bounded retries with exponential backoff + jitter for idempotent methods (`GET`, `HEAD`, `OPTIONS`, `PUT`, `DELETE` or verified `Idempotency-Key`), and strict body/header/timeout limits.
4. **Asynchronous Usage Analytics:**
   - Gateway pushes `UsageEvent` structs (no secrets, headers, or bodies) to the Laravel Go queue (`jobs.RecordUsageEvent`) with a unique `event_id` (UUID) for idempotent consumption.
   - Worker persists `request_events`, updates `endpoint_metrics` / `usage_aggregates`, reconciles `monthly_quotas`, and triggers threshold alerts (50%, 80%, 90%, 100%) once per threshold per billing period.

---

## 3. Database Schema (PostgreSQL, Shared Tables with Tenant Scoping)

All externally exposed resources use UUIDs (`uuid` column) alongside internal bigserial primary keys for joins/indexes:

- **Identity & Tenancy:** `users`, `sessions`, `organizations`, `organization_members` (roles: `owner`, `admin`, `developer`, `viewer`), `invitations`
- **Projects & Routing:** `projects` (envs: `development`, `staging`, `production`), `project_members`, `upstream_services`, `upstream_routes` (explicit method + path + required scopes)
- **API Keys:** `api_key_clients`, `api_keys` (`gf_live_<prefix>_<secret>` / `gf_test_<prefix>_<secret>`, SHA-256/HMAC-hashed secret, never stored plaintext), `api_key_scopes`
- **Plans & Quotas:** `plans` (`Free`, `Pro`, `Enterprise`), `subscriptions`, `rate_limit_rules`, `monthly_quotas`, `quota_reservations`
- **Analytics:** `request_events` (idempotent on `event_id`), `endpoint_metrics`, `usage_aggregates`
- **Notifications:** `webhook_endpoints` (encrypted/hashed signing secret), `webhook_deliveries`, `notification_preferences`, `notification_logs`
- **Operations:** `audit_logs`, `idempotency_keys`

---

## 4. Phased Implementation Plan

### Phase 0: Research, Docker & Project Bootstrap
- Add `docker-compose.yml` (PostgreSQL 17, Redis 7, Mailpit, Prometheus, Grafana, Tempo), `.env.example`, `Dockerfile`, and `Makefile`.
- Verify `go test ./...`, `npm run types:check`, and `npm run build` pass against live Docker PostgreSQL & Redis.
- Write initial `ARCHITECTURE.md` and `DEVELOPMENT.md`.

### Phase 1: Identity & Multi-Tenancy
- Implement session authentication (register, login, logout, password reset) using `auth.Session[models.User]`.
- Implement `organizations`, `organization_members`, `invitations`, and active-organization context middleware (never trusting client-supplied org IDs).
- Implement `Owner`, `Admin`, `Developer`, `Viewer` policies (`auth.Ability[User]`) returning `404` on cross-tenant access.
- Feature & security tests for cross-tenant isolation and privilege escalation.

### Phase 2: Projects & API Credentials
- Implement `projects`, `project_members`, `upstream_services`, and `upstream_routes`.
- Implement `api_key_clients`, `api_keys` (`gf_live_` / `gf_test_` generation, constant-time hash verification, single-display creation, expiration, rotation with overlap, immediate revocation), and `api_key_scopes`.
- Unit & feature tests for key lifecycle and scope matching.

### Phase 3: Gateway Engine (Data Plane)
- Build `services/gateway/`: correlation ID middleware, API key auth + Redis metadata cache, scope verification, route matching (method + path params), SSRF-safe `http.Transport`, timeouts, circuit breaker, bounded retries, and standardized JSON error contract (`401`, `403`, `404`, `429`, `502`, `503`, `504`).
- Security & integration tests against `httptest.Server` upstreams (including SSRF, DNS rebinding/private IP blocking, redirect blocking, header sanitization).

### Phase 4: Rate Limiting & Monthly Quotas
- Implement Redis Lua scripts for Fixed Window, Sliding-Window Counter, and Token Bucket.
- Implement hierarchical limit evaluation (endpoint -> API key -> client -> project -> organization -> plan) with `X-RateLimit-*` and `Retry-After` headers and configurable fail-closed/fail-open behavior.
- Implement atomic monthly quota reservation in Redis + PostgreSQL `monthly_quotas`/`quota_reservations` with UTC billing periods.
- Concurrency & race-detector tests (`go test -race`).

### Phase 5: Analytics Pipeline
- Dispatch `jobs.RecordUsageEvent` asynchronously from the gateway.
- Implement idempotent worker aggregation into `request_events`, `endpoint_metrics`, and `usage_aggregates`.
- Build PostgreSQL analytics queries (total/success/failed, error rate, p50/p95/p99 latency, top endpoints, top consumers, time series, status distribution) with filters.

### Phase 6: Notifications & Webhooks
- Implement threshold detection (50%, 80%, 90%, 100% once per period) and mailables (`APIKeyCreated`, `APIKeyRevoked`, `APIKeyExpiring`, `QuotaThresholdReached`, `UpstreamUnhealthy`) tested via Mailpit & `mailtest`.
- Implement SSRF-safe outbound webhooks with `HMAC-SHA256` signatures, timestamp replay protection, exponential backoff + jitter retries, delivery history, manual retry, and secret rotation.

### Phase 7: SaaS Dashboard & Frontend (Inertia + React + TypeScript)
- Install `lucide-react` and `recharts`.
- Build responsive dark/light theme layout with sidebar navigation: Overview, Organizations, Projects (with tabs), API Keys (one-time secret modal), API Routes, Rate Limits (precedence & conflict validation), Usage Analytics (real Recharts visualizations), Quotas, Webhooks, Notifications, Team Members, Settings, and OpenAPI 3.x project docs viewer.
- Verify `npm run types:check`, `npm run check`, and `npm run build`.

### Phase 8: Observability & Load Testing
- Wire OpenTelemetry tracing (incoming request -> auth -> tenant -> rate limit -> upstream -> queue -> worker) exporting to Tempo.
- Expose Prometheus `/metrics` endpoint, Grafana dashboards, and alert rules.
- Add `k6` load test suite and establish baseline RPS / p50 / p95 / p99 / error rate.

### Phase 9: Production Readiness & Documentation
- Complete full security & end-to-end verification (Section 24 Definition of Done).
- Add GitHub Actions CI workflow (`.github/workflows/ci.yml`: `gofmt`, `go vet`, `go test -race`, `tsc --noEmit`, `npm run build`, `govulncheck`).
- Finalize `README.md`, `ARCHITECTURE.md`, `DATABASE.md`, `SECURITY.md` (threat model), `API.md`, `DEPLOYMENT.md`, `DEVELOPMENT.md`, `CHANGELOG.md`, and ADRs.
