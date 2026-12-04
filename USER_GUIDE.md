# GateFlow User & Operator Guide

This guide explains how to set up, operate, and integrate **GateFlow**—from launching the platform and configuring your first API project to integrating consumer applications, managing rate limits and quotas, verifying signed webhooks, and troubleshooting common issues.

---

## Table of Contents

1. [Core Concepts](#1-core-concepts)
2. [Quick Start & Signing In](#2-quick-start--signing-in)
3. [Organizations, Workspaces & Team Roles](#3-organizations-workspaces--team-roles)
4. [Creating Projects & Registering API Routes](#4-creating-projects--registering-api-routes)
5. [Issuing, Rotating & Revoking API Keys](#5-issuing-rotating--revoking-api-keys)
6. [Configuring Rate Limits & Monthly Quotas](#6-configuring-rate-limits--monthly-quotas)
7. [Integrating a Consumer Application](#7-integrating-a-consumer-application)
8. [Monitoring Analytics, Quotas & Observability](#8-monitoring-analytics-quotas--observability)
9. [Email Notifications & Signed Webhooks](#9-email-notifications--signed-webhooks)
10. [Plans & Workspace Settings](#10-plans--workspace-settings)
11. [Troubleshooting](#11-troubleshooting)

---

## 1. Core Concepts

GateFlow separates management from runtime traffic into two logical planes:

- **Control Plane (Web Dashboard):** Used by owners, admins, developers, and viewers to manage organizations, projects, routes, API keys, rate-limit policies, quotas, webhooks, and analytics.
- **Data Plane (`/api/gw/{project_slug}/*`):** Receives external API consumer traffic, authenticates API keys, enforces scopes, rate limits, and monthly quotas, proxies requests safely to your upstream backend, and dispatches usage events asynchronously.

| Concept | Description |
| --- | --- |
| **Organization** | Top-level tenant boundary. All projects, keys, rate limits, webhooks, and analytics are strictly isolated per organization. |
| **Project** | Represents one API service (e.g. *Payments API*) in an environment (`development`, `staging`, `production`) pointing to a configured `upstream_base_url`. |
| **Upstream Route** | An explicit `HTTP Method + Public Path` mapping (e.g. `GET /payments/{id}` -> `/api/payments/{id}`) with optional required scopes. |
| **API Key** | A project-scoped credential (`gf_live_<prefix>_<secret>` or `gf_test_<prefix>_<secret>`) issued to a consumer with scopes, rate limits, monthly quota, and optional expiry. |
| **Rate Limit** | Short-term burst/throughput protection enforced atomically in Redis (`fixed_window`, `sliding_window`, `token_bucket`). |
| **Monthly Quota** | Billing-period request allocation tracked in UTC (`YYYY-MM`) independently of per-minute rate limits. |

---

## 2. Quick Start & Signing In

### Starting GateFlow Locally

1. **Start infrastructure** (PostgreSQL 17 on `:5433`, Redis 7 on `:6380`, Mailpit on `:1025` / `:8025`):
   ```bash
   make up
   ```
2. **Run migrations and seed demo data:**
   ```bash
   make migrate
   make seed
   ```
3. **Start the application:**
   - **Development mode** (hot-reload server, queue worker, Vite):
     ```bash
     make dev
     ```
   - **Compiled binary mode:**
     ```bash
     make build
     ./bin/gateflow              # Web + Gateway server on http://127.0.0.1:8000
     ./bin/gateflow queue:work   # Processes usage analytics & webhooks
     ./bin/gateflow schedule:work # Runs hourly expiring-key checks
     ```

> **Important:** Make sure the **queue worker** (`queue:work`) is running so gateway traffic is aggregated into Dashboard Analytics and threshold alerts/webhooks are delivered.

### Signing In or Creating an Account

- Open `http://127.0.0.1:8000/login`.
- **Demo account (seeded by `make seed`):**
  - Email: `admin@gateflow.dev`
  - Password: `password123`
- Or click **Create one** (`/register`) to register a new user and provision your own organization immediately.
- Use the **Light / System / Dark** toggle in the top-right of the login screen or sidebar header at any time; your choice persists across refreshes without flashing.

---

## 3. Organizations, Workspaces & Team Roles

### Switching or Creating Organizations
- Navigate to **Organizations** (`/organizations`) to create additional organizations or view workspaces you belong to.
- Use the **Workspace dropdown** in the left sidebar to switch your active organization context. GateFlow validates membership server-side on every switch and returns `404` for unauthorized organization IDs.

### Role Permissions Matrix

| Action | Owner | Admin | Developer | Viewer |
| --- | :---: | :---: | :---: | :---: |
| View overview, projects, analytics, quotas | Yes | Yes | Yes | Yes |
| Create/edit projects, routes, API keys, clients | Yes | Yes | Yes | No |
| Rotate / revoke API keys | Yes | Yes | Yes | No |
| Delete projects | Yes | Yes | No | No |
| Configure rate-limit rules & webhooks | Yes | Yes | No | No |
| Invite & manage developers/viewers | Yes | Yes | No | No |
| Invite admins or promote/demote owners | Yes | No | No | No |
| Change subscription plan or delete organization | Yes | No | No | No |

### Inviting Team Members
1. Open **Organizations -> Manage** (`/organizations/{id}`) or **Team Members** (`/organizations/{id}/members`).
2. Enter the invitee's email and select a role (`admin`, `developer`, or `viewer`), then click **Send Invitation**.
3. Copy the one-time invitation token shown in the banner and share it with your teammate.
4. Once signed in with the matching email address, they accept the invitation via `POST /invitations/{token}/accept`.
5. GateFlow protects against locking out a workspace: the last remaining `owner` cannot be demoted or removed (`422`).

---

## 4. Creating Projects & Registering API Routes

### Creating a Project
1. Go to **Projects** (`/projects`) and click **New Project**.
2. Fill in:
   - **Project Name:** e.g. `Payments API` (generates a unique gateway slug such as `payments-api-a1b2c3d4`).
   - **Environment:** `development`, `staging`, or `production`.
   - **Upstream Base URL:** Base URL of your backend service (e.g. `https://api.payments.example.com`).
   - **Default Timeout (ms):** Upstream request deadline (default `10000` ms).
   - **Max Idempotent Retries:** Number of automatic retries with exponential backoff + jitter for safe/idempotent requests (`0`–`3`).

> **SSRF Protection Notice:** By design, GateFlow blocks upstream connections to loopback (`127.0.0.0/8`, `::1`), private networks (`10.0.0.0/8`, `172.16.0.0/12`, `192.168.0.0/16`, `fc00::/7`), and cloud metadata endpoints (`169.254.169.254`) at TCP connect time. Always point projects to publicly routable hostnames/IPs in production.

### Configuring Upstream Routes
1. Open your project (`/projects/{id}`) and select the **API Routes** tab.
2. Add each endpoint you want consumers to access:
   - **Method:** `GET`, `POST`, `PUT`, `PATCH`, `DELETE`, `HEAD`, or `OPTIONS`
   - **Public Path:** Path exposed on GateFlow, supporting `{param}` placeholders (e.g. `/payments/{id}`)
   - **Upstream Path:** Path forwarded to your backend (e.g. `/api/v1/payments/{id}`)
   - **Required Scopes:** Comma-separated scopes required to call this route (e.g. `payments:read` or `payments:write`). Leave empty if any active key for the project may call it.
3. Click **OpenAPI 3.0 Spec** in the project header (or request `GET /projects/{id}/openapi.json`) to view/download the auto-generated OpenAPI 3.0.3 spec for consumer SDK generation.

---

## 5. Issuing, Rotating & Revoking API Keys

### Creating an API Key
1. Open your project (`/projects/{id}`) -> **API Keys** tab.
2. Enter:
   - **Key Name:** Descriptive label (e.g. `Acme Mobile Production`)
   - **Environment:** `Live` (`gf_live_...`) or `Test` (`gf_test_...`)
   - **Plan:** Select `Free`, `Pro`, `Enterprise`, or custom defaults
   - **Scopes:** Comma-separated permissions (e.g. `payments:read, payments:write`)
     - Exact match: `payments:read` matches only `payments:read`
     - Namespace wildcard: `payments:*` matches `payments:read`, `payments:write`, etc.
     - Global wildcard: `*` matches all scopes
   - **Override RPM / Monthly Quota** *(optional)*: Overrides plan limits for this specific key.
3. Click **Generate API Key**.
4. **Copy the full secret key immediately** using the **Copy Secret Key** button. GateFlow stores only an HMAC-SHA256 hash (`secret_hash`) and will never display the plaintext secret again.

### Zero-Downtime Key Rotation
1. Click **Rotate** next to an active key (in either `/projects/{id}` or `/api-keys`).
2. GateFlow issues a new key with the same scopes, plan, and limits while keeping the original key active during your transition window.
3. Update `GATEFLOW_API_KEY` in the consumer application and redeploy.
4. Click **Revoke** on the old key. Revocation updates PostgreSQL and immediately invalidates the key's Redis metadata cache (`gf:keymeta:<prefix>`), rejecting further calls with `401 Unauthorized`.

### Managing API Consumers / Clients
Use the **API Consumers / Clients** section at the bottom of **API Keys** (`/api-keys`) to register and track consumer organizations (`name`, `contact_email`).

---

## 6. Configuring Rate Limits & Monthly Quotas

### Adding Rate-Limit Rules
1. Navigate to **Rate Limits** (`/rate-limits`) *(Admin or Owner required)*.
2. Configure a rule:
   - **Algorithm:**
     - `sliding_window` *(recommended)* — Weighted sliding-window counter eliminating boundary bursts.
     - `fixed_window` — Simple per-interval counter aligned to Redis server time.
     - `token_bucket` — Smooth sustained rate with configurable burst capacity.
   - **Max Requests & Window (seconds):** e.g. `100` requests per `60` seconds.
   - **Priority:** Higher numbers are evaluated first.
   - **Scope:** Organization-wide, or narrowed to a specific **Project**, **API Key**, and/or **Environment**.
3. **Precedence:** Every enabled rule matching an incoming request is evaluated in descending priority order. If any matching rule rejects the request, GateFlow returns `429 Too Many Requests` immediately. If no custom rule matches, the key's `rate_limit_rpm` (or its assigned plan's RPM) applies.

### Monthly Quotas (UTC)
- Quotas are tracked per `(api_key_id, billing_period)` in **UTC** (`YYYY-MM`, e.g. `2026-12`).
- Every gateway request atomically reserves 1 unit in Redis before proxying so concurrent requests cannot overshoot the monthly limit.
- View real-time progress bars, overage policies (`block` / `allow`), and last triggered alert thresholds on **Quotas** (`/quotas`).
- **Redis Failure Policy:** Controlled by `GATEWAY_REDIS_FAIL_OPEN` (default `false`). When `false`, GateFlow fails closed (`503 Service Unavailable`) if Redis is unreachable rather than allowing unlimited traffic.

---

## 7. Integrating a Consumer Application

A consumer application requires **no proprietary SDK**. Point its HTTP client at your GateFlow project base URL and send the issued API key in either:
- `Authorization: Bearer gf_live_<prefix>_<secret>`
- `X-API-Key: gf_live_<prefix>_<secret>`

> **Security Best Practice:** Never embed GateFlow API keys in browser JavaScript or mobile binaries. Call GateFlow from your consumer's backend service and store the key in environment variables/secrets management.

### cURL Example
```bash
curl -i "http://127.0.0.1:8000/api/gw/<project-slug>/payments/pay_42?expand=customer" \
  -H "Authorization: Bearer gf_live_<prefix>_<secret>" \
  -H "X-Request-Id: trace-001"
```

### TypeScript / Node.js Example
```ts
const GATEWAY_URL = process.env.GATEFLOW_BASE_URL!; // e.g. https://gw.example.com/api/gw/payments-api-a1b2c3d4
const API_KEY = process.env.GATEFLOW_API_KEY!;

export async function createPayment(amount: number, idempotencyKey: string) {
  const response = await fetch(`${GATEWAY_URL}/payments`, {
    method: 'POST',
    headers: {
      Authorization: `Bearer ${API_KEY}`,
      'Content-Type': 'application/json',
      'Idempotency-Key': idempotencyKey, // Enables safe gateway retries for POST
      'X-Request-Id': crypto.randomUUID(),
    },
    body: JSON.stringify({ amount }),
  });

  if (response.status === 429) {
    const retryAfter = Number(response.headers.get('Retry-After') ?? '1');
    const body = await response.json();
    if (body?.error?.code === 'quota_exceeded') {
      throw new Error('Monthly API quota exhausted. Upgrade plan or contact provider.');
    }
    throw new Error(`Rate limited. Retry after ${retryAfter} seconds.`);
  }

  if (!response.ok) {
    const body = await response.json().catch(() => ({}));
    throw new Error(`Gateway error (${response.status}): ${body?.error?.message ?? response.statusText}`);
  }

  return response.json();
}
```

### Python (`requests`) Example
```python
import os, requests

resp = requests.get(
    f"{os.environ['GATEFLOW_BASE_URL']}/payments/pay_42",
    headers={"X-API-Key": os.environ["GATEFLOW_API_KEY"]},
    timeout=10,
)
print("Remaining in window:", resp.headers.get("X-RateLimit-Remaining"))
print("Request ID:", resp.headers.get("X-Request-Id"))
resp.raise_for_status()
data = resp.json()
```

### Response Headers & Error Handling
Every response includes:
- `X-Request-Id` — Correlation ID for tracing across GateFlow logs, OpenTelemetry traces, and your upstream.
- `X-RateLimit-Limit`, `X-RateLimit-Remaining`, `X-RateLimit-Reset` — Current window allowance.
- `Retry-After` — Seconds to wait before retrying (returned on `429`).

Standard JSON error codes:
- `401` (`missing_api_key`, `invalid_api_key`): Key missing, wrong, expired, or revoked.
- `403` (`insufficient_scope`, `project_mismatch`): Key lacks required route scope or belongs to a different project.
- `404` (`project_not_found`, `route_not_found`): Invalid project slug, disabled project, or unconfigured route.
- `413` (`payload_too_large`): Request exceeds 10 MiB limit.
- `429` (`rate_limit_exceeded`, `quota_exceeded`): Short-term rate limit or monthly UTC quota reached.
- `502` / `503` / `504`: Upstream error (or SSRF block), circuit breaker open / Redis down, or upstream timeout.

---

## 8. Monitoring Analytics, Quotas & Observability

### Dashboard Overview (`/dashboard`)
Shows organization-wide KPIs (Total Requests, Successful, Error Rate, p95 Latency, Active API Keys), **Requests Over Time**, **HTTP Status Distribution**, **Top Endpoints**, **Top API Consumers**, **Quota Utilization**, and **Recent Gateway Activity**.

### Usage Analytics (`/analytics`)
Use the filter bar to slice real PostgreSQL data by:
- **Project**
- **API Key**
- **Environment** (`production`, `staging`, `development`)
- **HTTP Method** (`GET`, `POST`, `PUT`, `PATCH`, `DELETE`)
- **Date Range** (`Date From` / `Date To`)

View exact `Avg`, `p50`, `p95`, and `p99` latencies computed with PostgreSQL `PERCENTILE_CONT`, plus Top Endpoints and Top API Consumers tables.

### Infrastructure Monitoring (Prometheus, Grafana, Tempo, Mailpit)
Start the full observability stack with `make up-all`:
- **Prometheus:** `http://127.0.0.1:9090` (scrapes `/metrics` and evaluates `deploy/prometheus/alerts.yml`)
- **Grafana:** `http://127.0.0.1:3000` (auto-provisioned with Prometheus + Tempo datasources and the **GateFlow API Gateway** dashboard)
- **Tempo:** `http://127.0.0.1:3200` (receives OpenTelemetry OTLP traces on `:4318`)
- **Mailpit:** `http://127.0.0.1:8025` (inspect all local transactional & quota threshold emails)

---

## 9. Email Notifications & Signed Webhooks

### Email Notifications
Ensure your organization has a **Billing & Alert Email** configured under **Settings** (`/settings`) or **Organizations -> Manage**. GateFlow automatically sends emails for:
- API key created & API key revoked
- API key expiring within 72 hours (checked hourly by `jobs.CheckExpiringAPIKeys`)
- Monthly quota thresholds crossed: **50%**, **80%**, **90%**, and **100%** (atomically sent once per threshold per API key per UTC billing period)

Toggle email/webhook preferences and inspect delivery history under **Notifications** (`/notifications`).

### Outbound Webhooks (`/webhooks`)
1. Register a public HTTPS endpoint URL (optionally scoped to one project) and click **Add Endpoint**.
2. Copy the one-time signing secret (`whsec_...`).
3. GateFlow signs every webhook POST with:
   - `X-GateFlow-Event`: Event type (e.g. `quota.threshold_reached`)
   - `X-GateFlow-Delivery`: Unique delivery UUID
   - `X-GateFlow-Signature`: `t=<unix_timestamp>,v1=<hex_hmac_sha256>`
4. Verify the signature in your receiver by computing `HMAC-SHA256(secret, "<timestamp>.<raw_body>")` using a constant-time comparison and rejecting timestamps older than 5 minutes (see code examples in [API.md](API.md)).
5. Failed deliveries automatically retry with exponential backoff + jitter (up to 5 attempts). You can also click **Retry** on any delivery row or **Rotate Secret** on an endpoint at any time.

---

## 10. Plans & Workspace Settings

Navigate to **Settings** (`/settings`) to:
- Update the workspace name and billing/alert email.
- View available subscription tiers (**Free**: 60 RPM / 10k monthly, **Pro**: 600 RPM / 500k monthly, **Enterprise**: 6,000 RPM / 10M monthly).
- Switch your organization's active plan *(Organization Owner only)* via the pluggable `billing.Provider` abstraction.

---

## 11. Troubleshooting

| Symptom | Likely Cause | Fix |
| --- | --- | --- |
| Gateway returns `502 upstream_error` when testing locally | Upstream URL points to `127.0.0.1`, `localhost`, or a private IP (`10.x`, `192.168.x`) blocked by SSRF protection | Use a public test upstream (e.g. `https://httpbin.org`) or run automated tests where `AllowLoopback` is enabled explicitly for `httptest.Server`. |
| Gateway requests succeed, but `/dashboard` and `/analytics` stay at `0` | Queue worker is not running | Start `./bin/gateflow queue:work` (or `make dev`) so `jobs.RecordUsageEvent` jobs are processed from Redis. |
| Gateway returns `503 rate_limiter_unavailable` or `quota_unavailable` | Redis is stopped or `REDIS_URL` is wrong | Run `make up` and verify `REDIS_URL=redis://127.0.0.1:6380` in `.env`. GateFlow fails closed by default for safety. |
| Gateway returns `403 insufficient_scope` | The route requires a scope (e.g. `payments:write`) not granted to the API key | Issue a key with the required scope (or `payments:*`) or update the route's required scopes. |
| Gateway returns `401 invalid_api_key` | Key is malformed, revoked, expired, or `APP_KEY` changed since key creation | Verify the full `gf_live_...` / `gf_test_...` token is passed in `Authorization: Bearer ...` or `X-API-Key` and hasn't been revoked or expired. |
| `go run . migrate` cancels with "The application is in production" | `APP_ENV` is unset or `production` | Set `APP_ENV=local` in `.env` for dev, or pass `go run . migrate --force` in CI/production. |
