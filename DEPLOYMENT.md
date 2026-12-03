# GateFlow Deployment Guide

## Process Topology
Run three separate processes from the same `gateflow` binary:
1. **Web / Gateway Server:** `./gateflow` (HTTP Control Plane + Data Plane)
2. **Queue Worker:** `./gateflow queue:work` (analytics aggregation, threshold alerts, webhook delivery)
3. **Scheduler:** `./gateflow schedule:run` (recurring maintenance tasks)

## Docker / Linux VPS Deployment
1. Build production image with `docker build -t gateflow:latest .`.
2. Provision PostgreSQL 17 and Redis 7 with persistent volumes.
3. Set required environment variables: `APP_ENV=production`, `APP_KEY`, `DATABASE_URL`, `REDIS_URL`, `GATEWAY_REDIS_FAIL_OPEN=false`, `OTEL_EXPORTER_OTLP_TRACES_ENDPOINT`.
4. Run migrations before starting traffic: `./gateflow migrate`.

## Backup, Migration & Rollback
- **Backups:** Schedule automated `pg_dump` / WAL archiving for PostgreSQL and AOF snapshots for Redis.
- **Migrations:** Forward-only via `./gateflow migrate`; test against staging before production rollout.
- **Secret Rotation:** Rotate `APP_KEY` carefully; API keys and webhook secrets support zero-downtime overlap rotation via the Control Plane.
- **Graceful Shutdown & Rollback:** Send `SIGTERM` to drain in-flight HTTP requests and queue jobs; roll back by redeploying the previous container image tag.
