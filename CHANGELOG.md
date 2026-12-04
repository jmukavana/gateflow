# Changelog

All notable changes to GateFlow are documented in this file.

## [0.1.0] - 2026-12-04

### Added
- **Multi-Tenancy & RBAC:** Organizations, `owner`/`admin`/`developer`/`viewer` roles, token-hashed invitations, active-workspace switcher, audit logs, and cross-tenant `404` isolation.
- **Projects & API Credentials:** Environment-scoped projects, explicit HTTP method + path routing, `Free`/`Pro`/`Enterprise` plans, `billing.Provider` abstraction, `gf_live_`/`gf_test_` keys with HMAC-SHA256 hashing, Redis credential caching with synchronous revocation invalidation, overlap rotation, expiration, API clients, and granular scopes.
- **Gateway Data Plane (`/api/gw/{project}/{path...}`):** Connect-time SSRF-safe reverse proxy, header sanitization, streaming responses, per-host circuit breaker, bounded retries for idempotent requests, correlation IDs, and standardized JSON errors.
- **Distributed Rate Limiting & Monthly Quotas:** Atomic Redis Lua scripts using Redis `TIME` (Fixed Window, Sliding-Window Counter, Token Bucket), fail-closed defaults, `X-RateLimit-*` / `Retry-After` headers, and atomic UTC monthly quota reservations.
- **Asynchronous Usage Analytics:** Idempotent `jobs.RecordUsageEvent` ingestion, hourly/daily rollups, PostgreSQL `p50`/`p95`/`p99` latency queries, Top Endpoints, Top Consumers, and date-range/dimension filters.
- **Notifications & Webhooks:** Once-per-threshold (`50%`/`80%`/`90%`/`100%`) alerts, lifecycle mailables (`APIKeyCreated`, `APIKeyRevoked`, `APIKeyExpiringSoon`, `UpstreamRepeatedFailures`), hourly expiring-key scheduled checks, and SSRF-safe `HMAC-SHA256` signed webhooks with replay protection, retries, manual retry, and secret rotation.
- **SaaS Dashboard:** Responsive Inertia v3 + React 19 + Tailwind CSS v4 interface with zero-flash Light / System / Dark theming, Recharts visualizations, confirmation dialogs, toast notifications, and per-project OpenAPI 3.0.3 export.
- **Observability & CI/CD:** OpenTelemetry tracing, Prometheus `/metrics` & alert rules, Grafana auto-provisioned dashboard, Docker Compose full stack, `k6` load test + verified local load baseline, and GitHub Actions CI.
