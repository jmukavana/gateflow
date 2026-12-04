# GateFlow Database Design & Retention

GateFlow uses **PostgreSQL 17** with forward-only migrations in `database/migrations/` registered in `database/migrations/migrations.go`. Every externally exposed entity carries a non-enumerable `uuid` (`UUID UNIQUE`) alongside an internal `bigserial` `id` primary key for compact joins and B-tree indexes.

## Entity-Relationship Diagram

```mermaid
erDiagram
    users ||--o{ organization_members : belongs_to
    organizations ||--o{ organization_members : has
    organizations ||--o{ invitations : sends
    organizations ||--o{ subscriptions : holds
    plans ||--o{ subscriptions : defines
    organizations ||--o{ projects : owns
    projects ||--o{ upstream_services : defines
    projects ||--o{ upstream_routes : exposes
    projects ||--o{ api_keys : issues
    api_key_clients ||--o{ api_keys : assigned_to
    api_keys ||--o{ api_key_scopes : grants
    api_keys ||--o{ monthly_quotas : tracks
    monthly_quotas ||--o{ quota_reservations : reserves
    organizations ||--o{ rate_limit_rules : configures
    organizations ||--o{ request_events : records
    projects ||--o{ endpoint_metrics : aggregates
    api_keys ||--o{ usage_aggregates : summarizes
    organizations ||--o{ webhook_endpoints : registers
    webhook_endpoints ||--o{ webhook_deliveries : attempts
    organizations ||--o{ notification_logs : audits
    organizations ||--o{ audit_logs : logs
```

## Table Reference

### Identity & Multi-Tenancy
| Table | Purpose | Key Constraints & Indexes |
| --- | --- | --- |
| `users` | Registered Control Plane accounts | `email` unique |
| `sessions` | Framework-managed database sessions | `user_id`, `last_activity` |
| `organizations` | Tenant root entity | `uuid` unique, `slug` unique, `owner_id` FK |
| `organization_members` | User-to-organization RBAC (`owner`, `admin`, `developer`, `viewer`) | unique `(organization_id, user_id)`, index `(user_id, organization_id)` |
| `invitations` | Pending member invitations (SHA-256 `token_hash`) | `token_hash` unique, index `(organization_id, email)` |
| `audit_logs` | Immutable Control Plane security trail | index `(organization_id, created_at)` |

### Projects, Routing & Credentials
| Table | Purpose | Key Constraints & Indexes |
| --- | --- | --- |
| `plans` | `Free`, `Pro`, `Enterprise` plan limits | `slug` unique, `name` unique |
| `subscriptions` | Active & historical organization plan assignments | index `(organization_id, status)` |
| `projects` | Gateway projects (`development`, `staging`, `production`) | `slug` unique, index `(organization_id, status)` |
| `project_members` | Project-level role overrides | unique `(project_id, user_id)` |
| `upstream_services` | Named upstream targets per project | index `(project_id)` |
| `upstream_routes` | Explicit method + public path -> upstream path + required scopes | unique `(project_id, method, public_path)` |
| `api_key_clients` | External consumer metadata | index `(organization_id)` |
| `api_keys` | Hashed credentials (`prefix`, HMAC-SHA256 `secret_hash`, rotation link) | `prefix` unique, index `(project_id, revoked_at)` |
| `api_key_scopes` | Granted permission scopes per key | unique `(api_key_id, scope)` |

### Rate Limiting, Quotas & Idempotency
| Table | Purpose | Key Constraints & Indexes |
| --- | --- | --- |
| `rate_limit_rules` | Hierarchical limits (`fixed_window`, `sliding_window`, `token_bucket`) | index `(organization_id, is_enabled)`, `(project_id, is_enabled)` |
| `monthly_quotas` | UTC billing-period (`YYYY-MM`) quota tracking & alert threshold watermark | unique `(api_key_id, billing_period)` |
| `quota_reservations` | Transactional reservation records | `request_id` unique |
| `idempotency_keys` | Deduplication store for retried mutating requests | unique `(api_key_id, key)`, index `(expires_at)` |

### Analytics & Notifications
| Table | Purpose | Key Constraints & Indexes |
| --- | --- | --- |
| `request_events` | Individual gateway usage events (no secrets or bodies) | `event_id` unique (idempotency), index `(organization_id, occurred_at)`, `(project_id, occurred_at)` |
| `endpoint_metrics` | Hourly rolled-up per-endpoint stats | unique `(project_id, bucket_hour, method, matched_route)` |
| `usage_aggregates` | Daily rolled-up per-key usage stats | unique `(api_key_id, bucket_date)` |
| `webhook_endpoints` | Registered webhook URLs & signing secrets | index `(organization_id, is_enabled)` |
| `webhook_deliveries` | Outbound delivery attempts, HTTP status & retry state | index `(webhook_endpoint_id, status)` |
| `notification_preferences` | Per-user/org email & webhook alert preferences | unique `(organization_id, user_id)` |
| `notification_logs` | Sent alert history & duplicate-prevention log | index `(organization_id, created_at)` |

## Transaction Boundaries
- **Organization Creation:** Creates `organizations`, initial `owner` `organization_members` row, and `audit_logs` atomically inside `db.Transaction`.
- **API Key Creation & Rotation:** Creates `api_keys`, `api_key_scopes`, optional old-key revocation, and `audit_logs` inside `db.Transaction`.
- **Usage Ingestion (`jobs.RecordUsageEvent`):** Idempotently inserts `request_events`, upserts `endpoint_metrics` & `usage_aggregates`, increments `monthly_quotas.used_count`, and atomically claims alert thresholds inside `db.Transaction`.

## Retention & Archival Strategy
- `request_events`: Retain raw events for 30–90 days (configurable per plan); partition monthly by `occurred_at` and archive cold partitions to object storage before dropping.
- `endpoint_metrics` & `usage_aggregates`: Retain indefinitely for long-term analytics and billing history.
- `idempotency_keys`: Automatically purged hourly by `jobs.CheckExpiringAPIKeys` once `expires_at < NOW()`.
