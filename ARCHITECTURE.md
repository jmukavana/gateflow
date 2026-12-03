# GateFlow Architecture

## Overview

GateFlow is a multi-tenant API Gateway and Rate-Limiting SaaS built on **Laravel for Go** (`go.laravel.com v0.1.1`), PostgreSQL, Redis, and React + Inertia v3.

It uses a **modular monolithic architecture** with two logically separated planes:

1. **Control Plane (`handlers/`, `actions/`, `models/`, `resources/js/`)**
   - Manages user accounts, organizations, memberships, RBAC (`owner`, `admin`, `developer`, `viewer`), projects, upstream services/routes, API keys, rate-limit policies, plans, quotas, webhooks, and analytics dashboards.
   - Protected by session authentication (`auth.Session[models.User]`), CSRF protection, and tenant-scoped `auth.Ability[models.User]` policies.
2. **Data Plane (`services/gateway/`, `routes/api.go`)**
   - Executes live API traffic on `/gw/{project_slug}/*` without browser session/CSRF overhead.
   - Pipeline: Correlation ID -> API Key Auth & Metadata Cache -> Scope Verification -> Route Matching -> Hierarchical Redis Rate Limiting -> Atomic Monthly Quota Reservation -> SSRF-Safe Reverse Proxy (with Circuit Breaker & Bounded Retries) -> Asynchronous `UsageEvent` Queue Dispatch.
   - Designed behind explicit Go interfaces/services so the Data Plane can be extracted into a standalone Go service if traffic scales independently.

## Key Architectural Decision Records (ADRs)

- **ADR-001: Shared PostgreSQL Tables with Foreign-Key Tenant Scoping** — Every tenant-owned record carries `organization_id` (and `project_id` where applicable) with composite indexes and strict server-side membership derivation. Avoids schema-per-tenant migration complexity while maintaining strong isolation.
- **ADR-002: Redis Lua Scripts for Rate Limiting & Atomic Quota Reservations** — Fixed window, sliding-window counter, and token bucket algorithms execute atomically in Redis using Redis `TIME`, preventing race conditions under concurrent traffic. Production defaults to fail-closed when Redis is unavailable.
- **ADR-003: Asynchronous Analytics via Queue** — The Data Plane never blocks on PostgreSQL analytics writes. It enqueues `jobs.RecordUsageEvent` with a UUID `event_id` for idempotent worker aggregation.
- **ADR-004: Connect-Time SSRF Protection** — Upstream connections use a custom `net.Dialer` `Control` hook validating resolved IP addresses at connect time (blocking loopback, private RFC1918/RFC4193, link-local/cloud metadata, and multicast ranges) and disabling unvalidated redirects.
