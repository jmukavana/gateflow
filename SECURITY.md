# Security Policy & Threat Model

## Reporting a Vulnerability

If you discover a security vulnerability in GateFlow, please report it privately via GitHub Security Advisories on this repository rather than opening a public issue. Include reproduction steps, affected component, and potential impact. We aim to acknowledge reports within 48 hours and release a fix promptly.

---

## Threat Model

### 1. Primary Assets
- **API Key Secrets (`gf_live_*`, `gf_test_*`)** and their HMAC-SHA256 digests.
- **Webhook Signing Secrets (`whsec_*`)** used for `X-GateFlow-Signature`.
- **Multi-Tenant Control Plane Data** (organizations, memberships, upstream configurations, analytics).
- **Internal Network Perimeter** reachable from the GateFlow server and queue workers.

### 2. Trust Boundaries
| Boundary | Controls |
| --- | --- |
| **Browser <-> Control Plane** | Encrypted `HttpOnly` session cookies (`auth.Session[models.User]`), CSRF validation on all state-changing routes, typed `r.Validate[T]()` input structs preventing mass assignment. |
| **Tenant A <-> Tenant B** | Server-side `organization_members` resolution; never trusting client-supplied `organization_id` or `project_id`; `auth.Ability[models.User]` returning `404` (`auth.DenyAsNotFound()`) to prevent ID enumeration. |
| **API Consumer <-> Data Plane (`/api/gw/*`)** | Stateless API key authentication, constant-time HMAC-SHA256 verification (`subtle.ConstantTimeCompare`), explicit scope matching, 10 MiB body limit, Redis Lua rate limiting & quota enforcement. |
| **Data Plane / Worker <-> External Upstreams & Webhooks** | Connect-time `net.Dialer.Control` IP filter blocking loopback, RFC1918/RFC4193, link-local/cloud metadata (`169.254.169.254`), and unvalidated redirects. |

### 3. Attack Surfaces & Mitigations
| Threat | Mitigation Implemented |
| --- | --- |
| **Cross-Tenant IDOR / Org Switching** | All org/project/route/key/rule/webhook handlers check `MembershipFor(ctx, orgID, userID)` and return `404` for non-members. Covered by `tests/feature/organizations_test.go`. |
| **Privilege Escalation** | Role hierarchy (`owner > admin > developer > viewer`) enforces that admins cannot promote to admin/owner, remove owners, or delete organizations; last owner cannot be demoted or removed. |
| **Credential Leakage** | Plaintext API key secrets are never stored in PostgreSQL, never logged, tagged `json:"-"` on `models.APIKey.SecretHash`, and flashed once at creation/rotation. |
| **Stale Revoked Key in Cache** | Revocation synchronously invalidates `gf:keymeta:<prefix>` in Redis; verified by `TestKeyCacheInvalidationClientsPlanOpenAPIAndMetrics`. |
| **SSRF & DNS Rebinding** | `services/gateway.NewSafeHTTPClient` validates the resolved destination IP at TCP `connect()` time and disables automatic redirects (`http.ErrUseLastResponse`). Applied to both reverse proxying and webhook delivery. |
| **Header Spoofing & Credential Forwarding** | Hop-by-hop headers, `Authorization`, `X-API-Key`, `Cookie`, `Host`, and client-supplied `X-Forwarded-*` headers are stripped before proxying to upstreams. |
| **Concurrent Quota / Rate-Limit Bypass** | All limiters and quota reservations execute atomically in Redis Lua scripts; Redis outage defaults to fail-closed (`503`). |
| **Webhook Forgery & Replay** | Outbound webhooks carry `X-GateFlow-Signature: t=<unix>,v1=<hmac-sha256>` validated with constant-time HMAC comparison and timestamp tolerance window. |
| **SQL Injection** | All queries use parameterized builders (`model.Query`) or `?`-bound `db.Exec`/`db.Select` placeholders; user input is never interpolated into SQL. |
