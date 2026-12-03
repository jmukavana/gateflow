# GateFlow Database Schema & Retention

## Relational Model (PostgreSQL)
GateFlow uses shared PostgreSQL tables with foreign-key tenant scoping (`organization_id`, `project_id`) and UUID public identifiers (`uuid` column) alongside `bigserial` primary keys.

- **Identity:** `users`, `sessions`, `organizations`, `organization_members`, `invitations`, `audit_logs`
- **Projects & Routing:** `projects`, `project_members`, `upstream_services`, `upstream_routes`
- **Credentials:** `api_key_clients`, `api_keys`, `api_key_scopes`
- **Plans & Quotas:** `plans`, `subscriptions`, `rate_limit_rules`, `monthly_quotas`, `quota_reservations`
- **Analytics:** `request_events` (idempotent on `event_id`), `endpoint_metrics`, `usage_aggregates`
- **Notifications:** `webhook_endpoints`, `webhook_deliveries`, `notification_preferences`, `notification_logs`

## Retention & Archival
- `request_events`: Retain raw events for 30–90 days (configurable by plan); partition or archive older rows to cold storage.
- `endpoint_metrics` & `usage_aggregates`: Retain indefinitely for historical billing and trend reporting.
- `monthly_quotas`: Keyed by `(api_key_id, billing_period)` in UTC (`YYYY-MM`).
