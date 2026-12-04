# GateFlow Deployment Guide

## 1. Process Topology

GateFlow ships as a single compiled Go binary (`/usr/local/bin/gateflow`) with embedded views and built frontend assets (`public/build`). Run three independent processes in production:

1. **Web & Gateway Server:** `gateflow` — serves the Control Plane UI and `/api/gw/*` Data Plane on port `8000` (health check: `GET /up`, metrics: `GET /metrics`).
2. **Queue Worker:** `gateflow queue:work` — processes `jobs.RecordUsageEvent`, `jobs.DeliverWebhook`, and `jobs.CheckExpiringAPIKeys`.
3. **Scheduler:** `gateflow schedule:work` — triggers hourly expiring-key alerts and idempotency cleanup.

---

## 2. Required Production Environment Variables

| Variable | Example / Default | Purpose |
| --- | --- | --- |
| `APP_ENV` | `production` | Application environment |
| `APP_DEBUG` | `false` | Disable verbose stack traces |
| `APP_KEY` | `base64:...` | 32-byte encryption & API key HMAC pepper |
| `APP_URL` | `https://gateflow.example.com` | External base URL |
| `DATABASE_URL` | `postgres://user:pass@host:5432/gateflow?sslmode=require` | Primary PostgreSQL 17 connection |
| `REDIS_URL` | `rediss://user:pass@host:6379` | Redis / Valkey for rate limits, quotas, key cache & queues |
| `CACHE_STORE` | `redis` | Framework cache driver |
| `QUEUE_CONNECTION` | `redis` | Background queue driver |
| `SESSION_DRIVER` | `database` | Encrypted session persistence |
| `GATEWAY_REDIS_FAIL_OPEN` | `false` | **Fail-closed** when Redis is unreachable |
| `OTEL_EXPORTER_OTLP_TRACES_ENDPOINT` | `http://tempo:4318/v1/traces` | OpenTelemetry OTLP HTTP endpoint |
| `MAIL_MAILER` / `RESEND_API_KEY` | `resend` | Transactional & threshold alert email delivery |

---

## 3. Deployment Options

### A. Docker Compose (Linux VPS)
```bash
# Build and launch app, worker, scheduler, Postgres, Redis, Mailpit, Tempo, Prometheus, Grafana
docker compose --profile full up -d --build

# Run forward-only database migrations
docker compose --profile full exec app gateflow migrate --force
```
Place Caddy or Nginx in front of port `8000` for TLS termination and HTTP/2.

### B. Cloud Container Platform (ECS / Fly.io / Cloud Run / Kubernetes)
- Build the multi-stage `Dockerfile` and push to your container registry.
- Run a one-off release task executing `gateflow migrate --force` before rolling out new replicas.
- Scale `app` replicas horizontally behind a load balancer (all rate limits, quotas, and key caches are shared in Redis).
- Run `worker` replicas scaled by Redis queue depth and a single `scheduler` instance.

### C. Laravel Cloud
When deploying to Laravel Cloud's Go runtime, configure the web service (`gateflow`), a dedicated background worker (`gateflow queue:work`), and scheduled tasks (`gateflow schedule:run` every minute), backed by managed PostgreSQL and Redis/Valkey.

---

## 4. Operations Runbook

- **Database Migrations:** Always forward-only via `gateflow migrate --force`. Test against a staging snapshot first; never edit previously applied migrations.
- **Backups:** Configure daily automated `pg_dump` + continuous PostgreSQL WAL archiving (PITR) and Redis AOF persistence (`--appendonly yes`). Test restore drills monthly.
- **Secret Rotation:** Rotate client API keys using zero-downtime overlap rotation (`POST /projects/{id}/api-keys/{key}/rotate` with `revoke_old: false`), and rotate webhook secrets via `POST /webhooks/{id}/rotate`.
- **Log Retention:** Emit structured JSON logs to `stderr`, ship to centralized logging (Loki/CloudWatch/Datadog), and retain 30–90 days.
- **Graceful Shutdown & Rollback:** Send `SIGTERM` to drain active HTTP connections and in-flight queue jobs before container stop. To roll back a bad release, redeploy the previous immutable container image tag (keeping additive forward-only schema migrations backward-compatible).
