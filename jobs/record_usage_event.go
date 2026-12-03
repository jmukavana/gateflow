package jobs

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.laravel.com/db"
)

type RecordUsageEvent struct {
	EventID        uuid.UUID
	RequestID      string
	OrganizationID int64
	ProjectID      int64
	APIKeyID       int64
	ClientID       *int64
	Method         string
	MatchedRoute   string
	StatusCode     int
	UpstreamStatus int
	LatencyMS      int64
	ResponseBytes  int64
	ErrorCategory  string
	Environment    string
	OccurredAt     time.Time
}

func (j RecordUsageEvent) Handle(ctx context.Context) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		res, err := db.Exec(ctx, `
			INSERT INTO request_events (
				event_id, request_id, organization_id, project_id, api_key_id, client_id,
				method, matched_route, status_code, upstream_status, latency_ms,
				response_bytes, error_category, environment, occurred_at
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT (event_id) DO NOTHING
		`,
			j.EventID, j.RequestID, j.OrganizationID, j.ProjectID, j.APIKeyID, j.ClientID,
			j.Method, j.MatchedRoute, j.StatusCode, j.UpstreamStatus, j.LatencyMS,
			j.ResponseBytes, j.ErrorCategory, j.Environment, j.OccurredAt.UTC(),
		)
		if err != nil {
			return err
		}

		affected, err := res.RowsAffected()
		if err != nil {
			return err
		}
		if affected == 0 {
			return nil
		}

		successInc := int64(0)
		failedInc := int64(0)
		if j.StatusCode >= 200 && j.StatusCode < 400 {
			successInc = 1
		} else {
			failedInc = 1
		}

		bucketHour := j.OccurredAt.UTC().Truncate(time.Hour)
		if _, err := db.Exec(ctx, `
			INSERT INTO endpoint_metrics (
				organization_id, project_id, bucket_hour, method, matched_route,
				total_requests, success_requests, failed_requests, total_latency_ms, max_latency_ms, updated_at
			) VALUES (?, ?, ?, ?, ?, 1, ?, ?, ?, ?, NOW())
			ON CONFLICT (project_id, bucket_hour, method, matched_route) DO UPDATE SET
				total_requests = endpoint_metrics.total_requests + 1,
				success_requests = endpoint_metrics.success_requests + EXCLUDED.success_requests,
				failed_requests = endpoint_metrics.failed_requests + EXCLUDED.failed_requests,
				total_latency_ms = endpoint_metrics.total_latency_ms + EXCLUDED.total_latency_ms,
				max_latency_ms = GREATEST(endpoint_metrics.max_latency_ms, EXCLUDED.max_latency_ms),
				updated_at = NOW()
		`, j.OrganizationID, j.ProjectID, bucketHour, j.Method, j.MatchedRoute, successInc, failedInc, j.LatencyMS, j.LatencyMS); err != nil {
			return err
		}

		bucketDate := j.OccurredAt.UTC().Format("2006-01-02")
		if _, err := db.Exec(ctx, `
			INSERT INTO usage_aggregates (
				organization_id, project_id, api_key_id, bucket_date,
				total_requests, success_requests, failed_requests, total_latency_ms, updated_at
			) VALUES (?, ?, ?, ?, 1, ?, ?, ?, NOW())
			ON CONFLICT (api_key_id, bucket_date) DO UPDATE SET
				total_requests = usage_aggregates.total_requests + 1,
				success_requests = usage_aggregates.success_requests + EXCLUDED.success_requests,
				failed_requests = usage_aggregates.failed_requests + EXCLUDED.failed_requests,
				total_latency_ms = usage_aggregates.total_latency_ms + EXCLUDED.total_latency_ms,
				updated_at = NOW()
		`, j.OrganizationID, j.ProjectID, j.APIKeyID, bucketDate, successInc, failedInc, j.LatencyMS); err != nil {
			return err
		}

		period := j.OccurredAt.UTC().Format("2006-01")
		if _, err := db.Exec(ctx, `
			UPDATE monthly_quotas SET used_count = used_count + 1, updated_at = NOW()
			WHERE api_key_id = ? AND billing_period = ?
		`, j.APIKeyID, period); err != nil {
			return err
		}

		if _, err := db.Exec(ctx, `
			UPDATE api_keys SET last_used_at = ? WHERE id = ?
		`, j.OccurredAt.UTC(), j.APIKeyID); err != nil {
			return err
		}

		return nil
	})
}
