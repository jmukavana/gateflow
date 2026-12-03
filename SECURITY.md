# GateFlow Security & Threat Model

## Primary Assets
- API Key secrets (`gf_live_*` / `gf_test_*`) and HMAC-SHA256 hashes
- Webhook signing secrets (`whsec_*`)
- Multi-tenant organization, project, and analytics records
- Upstream service endpoints and internal network perimeter

## Trust Boundaries
1. **Browser <-> Control Plane:** Session cookie (`HttpOnly`, `SameSite`, encrypted), CSRF token validation, `auth.Ability[User]` policies returning `404` on cross-tenant access.
2. **API Consumer <-> Data Plane (`/api/gw/*`):** Stateless API key authentication via `Authorization: Bearer` or `X-API-Key`, constant-time HMAC-SHA256 verification, explicit scope enforcement.
3. **Data Plane / Worker <-> Upstream & Webhook Destinations:** Connect-time `net.Dialer.Control` SSRF filter blocking loopback, RFC1918/RFC4193 private networks, link-local/cloud metadata (`169.254.169.254`), and unvalidated redirects.

## Mitigations
- **Secret Storage:** API key secrets are never stored in plaintext and are displayed only once at creation/rotation.
- **Header Sanitization:** Hop-by-hop headers, `Authorization`, `X-API-Key`, `Cookie`, `Host`, and `X-Forwarded-*` are stripped before forwarding to upstreams.
- **Rate Limiting & Quotas:** Atomic Redis Lua scripts using Redis `TIME`; fail-closed by default when Redis is unavailable.
- **Auditability:** All sensitive Control Plane mutations record structured `audit_logs`.
