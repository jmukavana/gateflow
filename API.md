# GateFlow API Reference

## 1. Gateway Data Plane

All external API traffic is routed through the Data Plane endpoint:

```text
ANY /api/gw/{project_slug}/{path...}
```

### Authentication
Provide a project-scoped API key via either header:
- `Authorization: Bearer gf_live_<prefix>_<secret>`
- `X-API-Key: gf_live_<prefix>_<secret>`

Test-environment keys use `gf_test_<prefix>_<secret>`. Incoming `Authorization`, `X-API-Key`, `Cookie`, and `X-Forwarded-*` headers are stripped before requests reach the upstream service.

### Example Request

```bash
curl -i "http://127.0.0.1:8000/api/gw/payments-api-a1b2c3d4/payments/pay_42?expand=customer" \
  -H "Authorization: Bearer gf_live_9f8e7d6c5b4a_..." \
  -H "X-Request-Id: req_custom_123"
```

### Standard Response Headers
| Header | Description |
| --- | --- |
| `X-Request-Id` | Request correlation ID (echoed if provided, otherwise UUIDv4) |
| `X-RateLimit-Limit` | Maximum requests allowed in the active window |
| `X-RateLimit-Remaining` | Remaining requests in the active window |
| `X-RateLimit-Reset` | Unix timestamp (seconds) when the current window resets |
| `Retry-After` | Seconds to wait before retrying (included on `429`) |

### Error Contract
All gateway-generated errors return JSON with a consistent envelope:

```json
{
  "error": {
    "code": "rate_limit_exceeded",
    "message": "Rate limit exceeded.",
    "request_id": "3e82bc91-7a28-42d4-91e8-76bd3e972f99"
  }
}
```

| HTTP Status | Error Codes | Cause |
| --- | --- | --- |
| `401` | `missing_api_key`, `invalid_api_key` | Missing, malformed, unknown, expired, or revoked API key |
| `403` | `insufficient_scope`, `project_mismatch` | Key lacks route's required scope or belongs to another project |
| `404` | `project_not_found`, `route_not_found` | Unknown/disabled project or unconfigured method+path route |
| `413` | `payload_too_large` | Request body exceeds 10 MiB limit |
| `429` | `rate_limit_exceeded`, `quota_exceeded` | Short-term Redis rate limit or UTC monthly quota exhausted |
| `502` | `upstream_error`, `invalid_upstream`, `upstream_read_error` | Upstream connection failure or SSRF policy rejection |
| `503` | `upstream_circuit_open`, `rate_limiter_unavailable`, `quota_unavailable` | Circuit breaker open or Redis unavailable (fail-closed) |
| `504` | `upstream_timeout` | Upstream exceeded configured `timeout_ms` |

---

## 2. Project OpenAPI 3.0.3 Export

Authenticated workspace members can download a project's generated OpenAPI 3.0.3 document at:

```text
GET /projects/{project}/openapi.json
```

---

## 3. Outbound Webhook Signature Verification

Every outbound webhook POST includes:
- `X-GateFlow-Event` (e.g. `quota.threshold_reached`)
- `X-GateFlow-Delivery` (delivery UUID)
- `X-GateFlow-Signature`: `t=<unix_timestamp>,v1=<hex_hmac_sha256>`

The signature is `HMAC-SHA256(secret, "<timestamp>.<raw_request_body>")`. Reject timestamps older than 5 minutes to prevent replay attacks.

### Verification Example (Go)
```go
mac := hmac.New(sha256.New, []byte(webhookSecret))
mac.Write([]byte(timestamp + "." + string(rawBody)))
expected := hex.EncodeToString(mac.Sum(nil))
valid := hmac.Equal([]byte(expected), []byte(receivedV1))
```

### Verification Example (Node.js)
```js
import crypto from 'node:crypto';

const expected = crypto
  .createHmac('sha256', webhookSecret)
  .update(`${timestamp}.${rawBody}`)
  .digest('hex');

const valid = crypto.timingSafeEqual(Buffer.from(expected), Buffer.from(receivedV1));
```
