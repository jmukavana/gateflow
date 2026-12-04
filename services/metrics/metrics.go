package metrics

import (
	"fmt"
	"strings"
	"sync/atomic"
)

// Standard Prometheus SLO latency buckets in seconds (5ms -> 10s).
var latencyBucketsSec = []float64{
	0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1.0, 2.5, 5.0, 10.0,
}

type Collector struct {
	RequestsTotal         atomic.Int64
	Requests2xx           atomic.Int64
	Requests4xx           atomic.Int64
	Requests5xx           atomic.Int64
	RateLimitRejections   atomic.Int64
	QuotaRejections       atomic.Int64
	ConcurrencyRejections atomic.Int64
	IdempotencyReplays    atomic.Int64
	CircuitBreakerTrips   atomic.Int64
	UpstreamErrors        atomic.Int64
	ActiveRequests        atomic.Int64
	DurationMSSum         atomic.Int64
	ConfigCacheHits       atomic.Int64
	ConfigCacheMisses     atomic.Int64

	// Lock-free cumulative histogram buckets (len(latencyBucketsSec)+1 for +Inf).
	durationBuckets [12]atomic.Int64
}

var Default = &Collector{}

func (c *Collector) RecordRequest(statusCode int, latencyMS int64) {
	if latencyMS < 0 {
		latencyMS = 0
	}
	c.RequestsTotal.Add(1)
	c.DurationMSSum.Add(latencyMS)

	sec := float64(latencyMS) / 1000.0
	for i, upper := range latencyBucketsSec {
		if sec <= upper {
			c.durationBuckets[i].Add(1)
		}
	}
	c.durationBuckets[len(latencyBucketsSec)].Add(1)

	switch {
	case statusCode >= 200 && statusCode < 400:
		c.Requests2xx.Add(1)
	case statusCode >= 400 && statusCode < 500:
		c.Requests4xx.Add(1)
	default:
		c.Requests5xx.Add(1)
	}
}

func (c *Collector) RenderPrometheus() string {
	var b strings.Builder

	b.WriteString("# HELP gateflow_gateway_requests_total Total gateway requests processed.\n")
	b.WriteString("# TYPE gateflow_gateway_requests_total counter\n")
	fmt.Fprintf(&b, "gateflow_gateway_requests_total{status=\"2xx\"} %d\n", c.Requests2xx.Load())
	fmt.Fprintf(&b, "gateflow_gateway_requests_total{status=\"4xx\"} %d\n", c.Requests4xx.Load())
	fmt.Fprintf(&b, "gateflow_gateway_requests_total{status=\"5xx\"} %d\n", c.Requests5xx.Load())

	b.WriteString("# HELP gateflow_gateway_rate_limit_rejections_total Total requests rejected by rate limiter.\n")
	b.WriteString("# TYPE gateflow_gateway_rate_limit_rejections_total counter\n")
	fmt.Fprintf(&b, "gateflow_gateway_rate_limit_rejections_total %d\n", c.RateLimitRejections.Load())

	b.WriteString("# HELP gateflow_gateway_quota_rejections_total Total requests rejected by monthly quota.\n")
	b.WriteString("# TYPE gateflow_gateway_quota_rejections_total counter\n")
	fmt.Fprintf(&b, "gateflow_gateway_quota_rejections_total %d\n", c.QuotaRejections.Load())

	b.WriteString("# HELP gateflow_gateway_concurrency_rejections_total Total requests rejected by max concurrency limiter.\n")
	b.WriteString("# TYPE gateflow_gateway_concurrency_rejections_total counter\n")
	fmt.Fprintf(&b, "gateflow_gateway_concurrency_rejections_total %d\n", c.ConcurrencyRejections.Load())

	b.WriteString("# HELP gateflow_gateway_idempotency_replays_total Total mutating requests served from idempotency cache.\n")
	b.WriteString("# TYPE gateflow_gateway_idempotency_replays_total counter\n")
	fmt.Fprintf(&b, "gateflow_gateway_idempotency_replays_total %d\n", c.IdempotencyReplays.Load())

	b.WriteString("# HELP gateflow_gateway_circuit_breaker_trips_total Total times an upstream circuit breaker transitioned to open.\n")
	b.WriteString("# TYPE gateflow_gateway_circuit_breaker_trips_total counter\n")
	fmt.Fprintf(&b, "gateflow_gateway_circuit_breaker_trips_total %d\n", c.CircuitBreakerTrips.Load())

	b.WriteString("# HELP gateflow_gateway_upstream_errors_total Total upstream proxy errors.\n")
	b.WriteString("# TYPE gateflow_gateway_upstream_errors_total counter\n")
	fmt.Fprintf(&b, "gateflow_gateway_upstream_errors_total %d\n", c.UpstreamErrors.Load())

	b.WriteString("# HELP gateflow_gateway_active_requests Currently in-flight gateway requests.\n")
	b.WriteString("# TYPE gateflow_gateway_active_requests gauge\n")
	fmt.Fprintf(&b, "gateflow_gateway_active_requests %d\n", c.ActiveRequests.Load())

	b.WriteString("# HELP gateflow_gateway_config_cache_total Gateway L1/L2 config snapshot cache lookups.\n")
	b.WriteString("# TYPE gateflow_gateway_config_cache_total counter\n")
	fmt.Fprintf(&b, "gateflow_gateway_config_cache_total{result=\"hit\"} %d\n", c.ConfigCacheHits.Load())
	fmt.Fprintf(&b, "gateflow_gateway_config_cache_total{result=\"miss\"} %d\n", c.ConfigCacheMisses.Load())

	b.WriteString("# HELP gateflow_gateway_request_duration_ms_sum Sum of gateway request durations in milliseconds.\n")
	b.WriteString("# TYPE gateflow_gateway_request_duration_ms_sum counter\n")
	fmt.Fprintf(&b, "gateflow_gateway_request_duration_ms_sum %d\n", c.DurationMSSum.Load())

	b.WriteString("# HELP gateflow_gateway_request_duration_seconds Gateway request duration histogram in seconds.\n")
	b.WriteString("# TYPE gateflow_gateway_request_duration_seconds histogram\n")
	for i, upper := range latencyBucketsSec {
		fmt.Fprintf(&b, "gateflow_gateway_request_duration_seconds_bucket{le=\"%g\"} %d\n", upper, c.durationBuckets[i].Load())
	}
	totalCount := c.durationBuckets[len(latencyBucketsSec)].Load()
	fmt.Fprintf(&b, "gateflow_gateway_request_duration_seconds_bucket{le=\"+Inf\"} %d\n", totalCount)
	fmt.Fprintf(&b, "gateflow_gateway_request_duration_seconds_sum %.6f\n", float64(c.DurationMSSum.Load())/1000.0)
	fmt.Fprintf(&b, "gateflow_gateway_request_duration_seconds_count %d\n", totalCount)

	return b.String()
}
