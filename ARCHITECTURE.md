# GateFlow Architecture

## 1. System Topology

GateFlow is structured as a **modular monolith** built on **Laravel for Go** (`go.laravel.com v0.1.1`) with two logically isolated planes that share one relational database and Redis cluster:

### Control Plane (`routes/web.go`, `handlers/`, `actions/`, `models/`, `resources/js/`)
- Handles browser authentication (`auth.Session[models.User]`), CSRF validation, organization & project management, RBAC policies, API credential issuance/rotation/revocation, rate-limit policy authoring, webhook configuration, and Recharts analytics dashboards.
- Every tenant-owned resource is verified against the authenticated user's `organization_members` record on the server; client-supplied `organization_id` values are never trusted.

### Data Plane (`routes/api.go`, `handlers/gateway/`, `services/gateway/`, `services/ratelimit/`)
- Mounted at `ANY /api/gw/{project}/{path...}` without browser session or CSRF middleware.
- Executes an explicit 10-step request pipeline:
  1. Generate or extract `X-Request-Id` correlation ID and start OpenTelemetry root span (`gateway.handle`).
  2. Extract API key (`Authorization: Bearer` or `X-API-Key`).
  3. Verify key via `KeyCache` (Redis 60s metadata cache + constant-time HMAC-SHA256 verification; invalidated immediately on revocation).
  4. Resolve active `Project` scoped to `apiKey.OrganizationID` and `apiKey.ProjectID`.
  5. Match enabled `UpstreamRoute` by HTTP method + parameterized path segments (`/payments/{id}`).
  6. Enforce explicit API key scopes (`actions.HasRequiredScopes`).
  7. Evaluate hierarchical Redis Lua rate-limit rules (Fixed Window, Sliding-Window Counter, Token Bucket) and attach `X-RateLimit-*` headers.
  8. Reserve 1 unit against the UTC monthly quota (`RedisQuotaManager` atomic Lua check-and-increment).
  9. Check per-host circuit breaker, enforce 10 MiB body limit, strip hop-by-hop and sensitive headers, inject W3C trace context, and proxy via connect-time SSRF-safe HTTP client with bounded retries for idempotent requests.
  10. Stream upstream response back and asynchronously dispatch `jobs.RecordUsageEvent` to Redis Queue.

### Extraction Path to Standalone Gateway Service
Because `services/gateway.Engine` depends only on explicit interfaces (`RateLimiter`, `QuotaManager`, `UsagePublisher`) and standard `net/http` primitives, the Data Plane can be extracted into a dedicated edge binary reading from Redis + a PostgreSQL read replica without rewriting any Control Plane handlers or UI.

---

## 2. Architectural Decision Records (ADRs)

### ADR-001: Shared PostgreSQL Tables with Foreign-Key Tenant Scoping
- **Context:** Multi-tenant SaaS can isolate data via database-per-tenant, schema-per-tenant, or shared tables with tenant foreign keys.
- **Decision:** Use shared PostgreSQL tables with `organization_id` (and `project_id`) foreign keys, composite indexes, UUID public identifiers, and strict `auth.Ability[models.User]` policies returning `404` (`auth.DenyAsNotFound()`) on cross-tenant access.
- **Trade-off:** Eliminates operational overhead of migrating thousands of schemas while requiring disciplined server-side scoping (enforced by dedicated cross-tenant security tests).

### ADR-002: Atomic Redis Lua Scripts with Redis `TIME`
- **Context:** Naive `GET` + `INCR` rate limiting and quota accounting suffer from check-then-act race conditions under concurrent traffic and clock skew across app nodes.
- **Decision:** Implement Fixed Window, Sliding-Window Counter, Token Bucket, and Monthly Quota reservations as atomic Redis Lua scripts using `redis.call("TIME")` as the single authoritative clock.
- **Failure Policy:** Configurable via `GATEWAY_REDIS_FAIL_OPEN`; defaults to `false` (**fail-closed**, returning `503 Service Unavailable`) in production to prevent silent unlimited traffic during Redis outages.

### ADR-003: Asynchronous, Idempotent Analytics Pipeline
- **Context:** Synchronous PostgreSQL analytics inserts on the Data Plane add tail latency and couple gateway availability to analytical query load.
- **Decision:** The gateway enqueues `jobs.RecordUsageEvent` carrying a unique `event_id` (UUID). Workers perform `INSERT INTO request_events ... ON CONFLICT (event_id) DO NOTHING`; if `RowsAffected == 0`, duplicate delivery is ignored before updating `endpoint_metrics`, `usage_aggregates`, and `monthly_quotas`.
- **Separation of Concerns:** Quota enforcement relies on atomic Redis reservations rather than eventually consistent analytics aggregates.

### ADR-004: Connect-Time SSRF & DNS-Rebinding Prevention
- **Context:** Validating a hostname before `http.Client.Do` is vulnerable to DNS rebinding (TOCTOU) and redirect-based SSRF.
- **Decision:** Enforce IP validation inside `net.Dialer.Control` at TCP `connect()` time against resolved IP addresses, blocking loopback, private RFC1918/RFC4193, link-local/cloud metadata (`169.254.0.0/16`, `fe80::/10`), CGNAT, multicast, and unspecified ranges, and disable automatic redirects (`http.ErrUseLastResponse`). Apply the identical transport to both gateway proxying and outbound webhook delivery.

### ADR-005: Redis Credential Caching with Synchronous Revocation Invalidation
- **Context:** Validating API keys against PostgreSQL on every request limits gateway throughput, while long-TTL caching delays revocation.
- **Decision:** Cache verified key metadata (including `SecretHash`, `ExpiresAt`, `RevokedAt`, and scopes) in Redis for 60s under `gf:keymeta:<prefix>` and call `KeyCache.Invalidate(ctx, prefix)` synchronously whenever a key is revoked.

### ADR-006: Payment-Provider Abstraction (`support/billing.Provider`)
- **Context:** MVP uses manually assigned plans (`Free`, `Pro`, `Enterprise`) without fake billing logic.
- **Decision:** Define `billing.Provider` (`AssignPlan`, `CancelSubscription`) with `ManualProvider` wired in `services/services.go`, allowing a Stripe or regional billing implementation to be swapped in cleanly later.
