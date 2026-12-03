package metrics

import (
	"fmt"
	"strings"
	"sync/atomic"
)

type Collector struct {
	RequestsTotal       atomic.Int64
	Requests2xx         atomic.Int64
	Requests4xx         atomic.Int64
	Requests5xx         atomic.Int64
	RateLimitRejections atomic.Int64
	QuotaRejections     atomic.Int64
	UpstreamErrors      atomic.Int64
	ActiveRequests      atomic.Int64
	DurationMSSum       atomic.Int64
}

var Default = &Collector{}

func (c *Collector) RecordRequest(statusCode int, latencyMS int64) {
	c.RequestsTotal.Add(1)
	c.DurationMSSum.Add(latencyMS)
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

	b.WriteString("# HELP gateflow_gateway_upstream_errors_total Total upstream proxy errors.\n")
	b.WriteString("# TYPE gateflow_gateway_upstream_errors_total counter\n")
	fmt.Fprintf(&b, "gateflow_gateway_upstream_errors_total %d\n", c.UpstreamErrors.Load())

	b.WriteString("# HELP gateflow_gateway_active_requests Currently in-flight gateway requests.\n")
	b.WriteString("# TYPE gateflow_gateway_active_requests gauge\n")
	fmt.Fprintf(&b, "gateflow_gateway_active_requests %d\n", c.ActiveRequests.Load())

	b.WriteString("# HELP gateflow_gateway_request_duration_ms_sum Sum of gateway request durations in milliseconds.\n")
	b.WriteString("# TYPE gateflow_gateway_request_duration_ms_sum counter\n")
	fmt.Fprintf(&b, "gateflow_gateway_request_duration_ms_sum %d\n", c.DurationMSSum.Load())

	return b.String()
}
