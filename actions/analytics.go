package actions

import (
	"context"
	"strings"

	"go.laravel.com/db"
)

type AnalyticsFilter struct {
	OrganizationID int64
	ProjectID      int64
	APIKeyID       int64
	Environment    string
	Method         string
	DateFrom       string
	DateTo         string
}

type ConsumerStat struct {
	APIKeyID       int64   `json:"api_key_id"`
	KeyName        string  `json:"key_name"`
	KeyPrefix      string  `json:"key_prefix"`
	TotalRequests  int64   `json:"total_requests"`
	FailedRequests int64   `json:"failed_requests"`
	AvgLatencyMS   float64 `json:"avg_latency_ms"`
}

type AnalyticsSummary struct {
	TotalRequests   int64   `json:"total_requests"`
	SuccessRequests int64   `json:"success_requests"`
	FailedRequests  int64   `json:"failed_requests"`
	ErrorRate       float64 `json:"error_rate"`
	AvgLatencyMS    float64 `json:"avg_latency_ms"`
	P50LatencyMS    float64 `json:"p50_latency_ms"`
	P95LatencyMS    float64 `json:"p95_latency_ms"`
	P99LatencyMS    float64 `json:"p99_latency_ms"`
}

type EndpointStat struct {
	Method          string  `json:"method"`
	MatchedRoute    string  `json:"matched_route"`
	TotalRequests   int64   `json:"total_requests"`
	SuccessRequests int64   `json:"success_requests"`
	FailedRequests  int64   `json:"failed_requests"`
	AvgLatencyMS    float64 `json:"avg_latency_ms"`
}

type StatusBucket struct {
	StatusGroup string `json:"status_group"`
	Count       int64  `json:"count"`
}

type TimeSeriesPoint struct {
	Bucket   string `json:"bucket"`
	Requests int64  `json:"requests"`
	Errors   int64  `json:"errors"`
}

func QueryAnalyticsSummary(ctx context.Context, f AnalyticsFilter) (AnalyticsSummary, error) {
	whereSQL, args := buildAnalyticsWhere(f)
	row, err := db.SelectOne[AnalyticsSummary](ctx, `
		SELECT
			COUNT(*) AS total_requests,
			COALESCE(SUM(CASE WHEN status_code >= 200 AND status_code < 400 THEN 1 ELSE 0 END), 0) AS success_requests,
			COALESCE(SUM(CASE WHEN status_code >= 400 THEN 1 ELSE 0 END), 0) AS failed_requests,
			COALESCE(AVG(latency_ms)::float8, 0) AS avg_latency_ms,
			COALESCE(PERCENTILE_CONT(0.50) WITHIN GROUP (ORDER BY latency_ms), 0) AS p50_latency_ms,
			COALESCE(PERCENTILE_CONT(0.95) WITHIN GROUP (ORDER BY latency_ms), 0) AS p95_latency_ms,
			COALESCE(PERCENTILE_CONT(0.99) WITHIN GROUP (ORDER BY latency_ms), 0) AS p99_latency_ms
		FROM request_events
		WHERE `+whereSQL, args...)
	if err != nil {
		return AnalyticsSummary{}, err
	}
	if row.TotalRequests > 0 {
		row.ErrorRate = float64(row.FailedRequests) / float64(row.TotalRequests) * 100.0
	}
	return row, nil
}

func QueryTopEndpoints(ctx context.Context, f AnalyticsFilter, limit int) ([]EndpointStat, error) {
	if limit <= 0 {
		limit = 10
	}
	whereSQL, args := buildAnalyticsWhere(f)
	args = append(args, limit)
	return db.Select[EndpointStat](ctx, `
		SELECT
			method,
			matched_route,
			COUNT(*) AS total_requests,
			COALESCE(SUM(CASE WHEN status_code >= 200 AND status_code < 400 THEN 1 ELSE 0 END), 0) AS success_requests,
			COALESCE(SUM(CASE WHEN status_code >= 400 THEN 1 ELSE 0 END), 0) AS failed_requests,
			COALESCE(AVG(latency_ms)::float8, 0) AS avg_latency_ms
		FROM request_events
		WHERE `+whereSQL+`
		GROUP BY method, matched_route
		ORDER BY total_requests DESC
		LIMIT ?`, args...)
}

func QueryStatusDistribution(ctx context.Context, f AnalyticsFilter) ([]StatusBucket, error) {
	whereSQL, args := buildAnalyticsWhere(f)
	return db.Select[StatusBucket](ctx, `
		SELECT
			CASE
				WHEN status_code >= 200 AND status_code < 300 THEN '2xx'
				WHEN status_code >= 300 AND status_code < 400 THEN '3xx'
				WHEN status_code >= 400 AND status_code < 500 THEN '4xx'
				ELSE '5xx'
			END AS status_group,
			COUNT(*) AS count
		FROM request_events
		WHERE `+whereSQL+`
		GROUP BY status_group
		ORDER BY status_group`, args...)
}

func QueryRequestsOverTime(ctx context.Context, f AnalyticsFilter) ([]TimeSeriesPoint, error) {
	whereSQL, args := buildAnalyticsWhere(f)
	return db.Select[TimeSeriesPoint](ctx, `
		SELECT
			TO_CHAR(DATE_TRUNC('hour', occurred_at), 'YYYY-MM-DD HH24:00') AS bucket,
			COUNT(*) AS requests,
			COALESCE(SUM(CASE WHEN status_code >= 400 THEN 1 ELSE 0 END), 0) AS errors
		FROM request_events
		WHERE `+whereSQL+`
		GROUP BY DATE_TRUNC('hour', occurred_at)
		ORDER BY DATE_TRUNC('hour', occurred_at) ASC
		LIMIT 168`, args...)
}

func QueryTopConsumers(ctx context.Context, f AnalyticsFilter, limit int) ([]ConsumerStat, error) {
	if limit <= 0 {
		limit = 10
	}
	whereSQL, args := buildAnalyticsWherePrefixed(f, "re.")
	args = append(args, limit)
	return db.Select[ConsumerStat](ctx, `
		SELECT
			re.api_key_id,
			ak.name AS key_name,
			ak.prefix AS key_prefix,
			COUNT(*) AS total_requests,
			COALESCE(SUM(CASE WHEN re.status_code >= 400 THEN 1 ELSE 0 END), 0) AS failed_requests,
			COALESCE(AVG(re.latency_ms)::float8, 0) AS avg_latency_ms
		FROM request_events re
		JOIN api_keys ak ON ak.id = re.api_key_id
		WHERE `+whereSQL+`
		GROUP BY re.api_key_id, ak.name, ak.prefix
		ORDER BY total_requests DESC
		LIMIT ?`, args...)
}

func buildAnalyticsWhere(f AnalyticsFilter) (string, []any) {
	return buildAnalyticsWherePrefixed(f, "")
}

func buildAnalyticsWherePrefixed(f AnalyticsFilter, prefix string) (string, []any) {
	clauses := []string{prefix + "organization_id = ?"}
	args := []any{f.OrganizationID}

	if f.ProjectID > 0 {
		clauses = append(clauses, prefix+"project_id = ?")
		args = append(args, f.ProjectID)
	}
	if f.APIKeyID > 0 {
		clauses = append(clauses, prefix+"api_key_id = ?")
		args = append(args, f.APIKeyID)
	}
	if f.Environment != "" {
		clauses = append(clauses, prefix+"environment = ?")
		args = append(args, f.Environment)
	}
	if f.Method != "" {
		clauses = append(clauses, prefix+"method = ?")
		args = append(args, strings.ToUpper(f.Method))
	}
	if f.DateFrom != "" {
		clauses = append(clauses, prefix+"occurred_at >= ?::timestamp")
		args = append(args, f.DateFrom)
	}
	if f.DateTo != "" {
		clauses = append(clauses, prefix+"occurred_at <= (?::date + INTERVAL '1 day')")
		args = append(args, f.DateTo)
	}
	return strings.Join(clauses, " AND "), args
}
