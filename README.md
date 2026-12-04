# GateFlow — Multi-Tenant API Gateway & Rate-Limiting SaaS

GateFlow is a multi-tenant API management, reverse proxy, distributed rate-limiting, and usage analytics platform built with **Laravel for Go** (`go.laravel.com v0.1.1`), **Go 1.27**, **PostgreSQL**, **Redis**, and **React + TypeScript + Inertia v3**.

## Features
- **Multi-Tenant Control Plane:** Organizations, RBAC (`owner`, `admin`, `developer`, `viewer`), invitations, audit logs, and strict cross-tenant isolation.
- **API Credentials:** Cryptographically random `gf_live_` / `gf_test_` keys, constant-time HMAC-SHA256 verification, granular scopes, expiration, overlap rotation, and immediate revocation.
- **SSRF-Safe Data Plane (`/api/gw/{project_slug}/*`):** Connect-time IP validation, header sanitization, circuit breaker, bounded retries for idempotent requests, and streaming responses.
- **Distributed Rate Limiting & Quotas:** Atomic Redis Lua scripts (Fixed Window, Sliding Window, Token Bucket) and atomic UTC monthly quota reservations with fail-closed defaults.
- **Async Analytics & Alerts:** Idempotent queued usage events, PostgreSQL p50/p95/p99 latency analytics, threshold emails (50%/80%/90%/100%), and HMAC-SHA256 signed webhooks.
- **Observability:** OpenTelemetry tracing, Prometheus `/metrics`, Grafana dashboard, and `k6` load tests.

## Measured Local Load Baseline
Measured via `TestGatewayConcurrentLoadBaseline` against live PostgreSQL 17, Redis 7, and local HTTP upstream (8 concurrent workers, full API key auth + Redis key cache + Redis sliding-window rate limit + Redis atomic monthly quota + reverse proxy):
- **Throughput:** ~1,222 req/s
- **Latency:** p50 `4.87 ms`, p95 `15.69 ms`, p99 `17.95 ms`
- **Error Rate:** `0%`

See [DEVELOPMENT.md](DEVELOPMENT.md), [ARCHITECTURE.md](ARCHITECTURE.md), [DATABASE.md](DATABASE.md), [SECURITY.md](SECURITY.md), [API.md](API.md), and [DEPLOYMENT.md](DEPLOYMENT.md).
