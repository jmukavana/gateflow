# GateFlow Gateway API Reference

## Data Plane Endpoint
`ANY /api/gw/{project_slug}/{path...}`

## Authentication
Pass your API key in either header:
- `Authorization: Bearer gf_live_<prefix>_<secret>`
- `X-API-Key: gf_live_<prefix>_<secret>`

## Standard Response Headers
- `X-Request-Id`: Correlation ID
- `X-RateLimit-Limit`: Maximum requests in the active window
- `X-RateLimit-Remaining`: Remaining requests in the active window
- `X-RateLimit-Reset`: Unix timestamp when the window resets
- `Retry-After`: Seconds to wait (present on `429`)

## Error Contract
```json
{
  "error": {
    "code": "rate_limit_exceeded",
    "message": "Rate limit exceeded.",
    "request_id": "..."
  }
}
```
Codes: `401` (`missing_api_key`, `invalid_api_key`), `403` (`insufficient_scope`, `project_mismatch`), `404` (`project_not_found`, `route_not_found`), `413` (`payload_too_large`), `429` (`rate_limit_exceeded`, `quota_exceeded`), `502` (`upstream_error`), `503` (`upstream_circuit_open`, `rate_limiter_unavailable`), `504` (`upstream_timeout`).

## OpenAPI 3.0 Spec
Authenticated Control Plane users can download a project's OpenAPI 3.0.3 spec at `GET /projects/{project}/openapi.json`.
