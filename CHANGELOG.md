# Changelog

## v0.1.0 — Initial GateFlow Release
- Multi-tenant organizations, RBAC (`owner`, `admin`, `developer`, `viewer`), invitations, and audit logs.
- Projects, upstream routes, and secure `gf_live_` / `gf_test_` API keys with scopes, expiration, overlap rotation, and revocation.
- SSRF-safe reverse proxy with circuit breaker, bounded retries, and standardized JSON error contract.
- Distributed Redis Lua rate limiting (fixed window, sliding window, token bucket) and atomic monthly quota reservations.
- Asynchronous usage analytics pipeline with idempotent worker aggregation and PostgreSQL percentile queries.
- Quota threshold email alerts and HMAC-SHA256 signed, SSRF-safe outbound webhooks.
- Inertia + React + TypeScript + Tailwind v4 SaaS dashboard with Recharts visualizations and OpenAPI 3.0 spec export.
- Prometheus `/metrics`, OpenTelemetry tracing, Grafana dashboard, k6 load test, and GitHub Actions CI.
