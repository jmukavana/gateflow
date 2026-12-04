package jobs

import (
	"context"
	"encoding/json"
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/mails"
	"app/models"
)

// lastUsedDebounce avoids row-lock contention on api_keys under high RPS by
// flushing last_used_at at most once per minute per API key per worker process.
var lastUsedDebounce sync.Map // key: apiKeyID (int64) -> time.Time

const lastUsedUpdateInterval = 60 * time.Second

func shouldUpdateLastUsed(apiKeyID int64, now time.Time) bool {
	if prev, ok := lastUsedDebounce.Load(apiKeyID); ok {
		if now.Sub(prev.(time.Time)) < lastUsedUpdateInterval {
			return false
		}
	}
	lastUsedDebounce.Store(apiKeyID, now)
	return true
}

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

type claimedThreshold struct {
	Crossed    int
	UsedCount  int64
	QuotaLimit int64
	Period     string
}

func (j RecordUsageEvent) Handle(ctx context.Context) error {
	var alert *claimedThreshold

	err := db.Transaction(ctx, func(ctx context.Context) error {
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

		if shouldUpdateLastUsed(j.APIKeyID, j.OccurredAt.UTC()) {
			if _, err := db.Exec(ctx, `
				UPDATE api_keys SET last_used_at = ? WHERE id = ?
			`, j.OccurredAt.UTC(), j.APIKeyID); err != nil {
				return err
			}
		}

		claimed, err := j.claimQuotaThreshold(ctx, period)
		if err != nil {
			return err
		}
		alert = claimed
		return nil
	})
	if err != nil {
		return err
	}

	// Execute all external I/O (SMTP mail + Redis webhook queue dispatch) strictly
	// AFTER the PostgreSQL transaction has committed and released all row locks.
	if alert != nil {
		j.dispatchQuotaAlerts(ctx, alert)
	}
	return nil
}

func (j RecordUsageEvent) claimQuotaThreshold(ctx context.Context, period string) (*claimedThreshold, error) {
	mq, err := model.Query[models.MonthlyQuota]().
		Where("api_key_id", "=", j.APIKeyID).
		Where("billing_period", "=", period).
		First(ctx)
	if err != nil || mq.QuotaLimit <= 0 {
		return nil, nil
	}

	thresholds := resolveOrgAlertThresholds(ctx, j.OrganizationID)
	pct := int((mq.UsedCount * 100) / mq.QuotaLimit)
	var crossed int
	for _, t := range thresholds {
		if pct >= t && mq.LastAlertThreshold < t {
			crossed = t
			break
		}
	}
	if crossed == 0 {
		return nil, nil
	}

	// Atomically claim the threshold so concurrent workers never send duplicate alerts
	res, err := db.Exec(ctx, `
		UPDATE monthly_quotas
		SET last_alert_threshold = ?, updated_at = NOW()
		WHERE id = ? AND last_alert_threshold < ?
	`, crossed, mq.ID, crossed)
	if err != nil {
		return nil, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return nil, nil
	}

	return &claimedThreshold{
		Crossed:    crossed,
		UsedCount:  mq.UsedCount,
		QuotaLimit: mq.QuotaLimit,
		Period:     period,
	}, nil
}

func (j RecordUsageEvent) dispatchQuotaAlerts(ctx context.Context, alert *claimedThreshold) {
	org, err := model.Find[models.Organization](ctx, j.OrganizationID)
	if err != nil {
		return
	}
	apiKey, err := model.Find[models.APIKey](ctx, j.APIKeyID)
	if err != nil {
		return
	}

	emailEnabled, webhookEnabled := resolveOrgNotificationChannels(ctx, org.ID)

	if emailEnabled && org.BillingEmail != nil && *org.BillingEmail != "" {
		_ = mail.To(mail.Addr(*org.BillingEmail)).Send(ctx, mails.QuotaThresholdReached{
			OrganizationName: org.Name,
			APIKeyName:       apiKey.Name,
			BillingPeriod:    alert.Period,
			ThresholdPercent: alert.Crossed,
			UsedCount:        alert.UsedCount,
			QuotaLimit:       alert.QuotaLimit,
		})
		_ = model.Create(ctx, &models.NotificationLog{
			UUID:             uuid.New(),
			OrganizationID:   org.ID,
			APIKeyID:         &apiKey.ID,
			Channel:          "email",
			EventType:        "quota.threshold_reached",
			Recipient:        *org.BillingEmail,
			ThresholdPercent: &alert.Crossed,
			BillingPeriod:    &alert.Period,
			Status:           "sent",
		})
	}

	if !webhookEnabled {
		return
	}

	endpoints, err := model.Query[models.WebhookEndpoint]().
		Where("organization_id", "=", org.ID).
		Where("is_enabled", "=", true).
		Get(ctx)
	if err != nil || len(endpoints) == 0 {
		return
	}

	payloadBytes, _ := json.Marshal(map[string]any{
		"event_id":          uuid.NewString(),
		"event_type":        "quota.threshold_reached",
		"organization_id":   org.UUID.String(),
		"project_id":        j.ProjectID,
		"api_key_id":        apiKey.UUID.String(),
		"billing_period":    alert.Period,
		"threshold_percent": alert.Crossed,
		"used_count":        alert.UsedCount,
		"quota_limit":       alert.QuotaLimit,
		"timestamp":         date.Now(ctx).UTC().Format(time.RFC3339),
	})

	for _, ep := range endpoints {
		if ep.ProjectID != nil && *ep.ProjectID != j.ProjectID {
			continue
		}
		if !endpointSubscribesTo(ep.Events, "quota.threshold_reached") {
			continue
		}
		del := models.WebhookDelivery{
			UUID:              uuid.New(),
			WebhookEndpointID: ep.ID,
			EventID:           uuid.New(),
			EventType:         "quota.threshold_reached",
			Payload:           string(payloadBytes),
			Status:            "pending",
		}
		if err := model.Create(ctx, &del); err == nil {
			_, _ = queue.Dispatch(ctx, DeliverWebhook{DeliveryID: del.ID})
		}
	}
}

func resolveOrgAlertThresholds(ctx context.Context, orgID int64) []int {
	defaults := []int{100, 90, 80, 50}
	prefs, err := model.Query[models.NotificationPreference]().
		Where("organization_id", "=", orgID).
		OrderByDesc("updated_at").
		Get(ctx)
	if err != nil || len(prefs) == 0 || prefs[0].Thresholds == nil || *prefs[0].Thresholds == "" {
		return defaults
	}
	var parsed []int
	if json.Unmarshal([]byte(*prefs[0].Thresholds), &parsed) != nil || len(parsed) == 0 {
		return defaults
	}
	sort.Sort(sort.Reverse(sort.IntSlice(parsed)))
	return parsed
}

func resolveOrgNotificationChannels(ctx context.Context, orgID int64) (emailEnabled, webhookEnabled bool) {
	prefs, err := model.Query[models.NotificationPreference]().
		Where("organization_id", "=", orgID).
		OrderByDesc("updated_at").
		Get(ctx)
	if err != nil || len(prefs) == 0 {
		return true, true
	}
	return prefs[0].EmailEnabled, prefs[0].WebhookEnabled
}

func endpointSubscribesTo(eventsJSON *string, eventType string) bool {
	if eventsJSON == nil || *eventsJSON == "" {
		return true
	}
	var list []string
	if err := json.Unmarshal([]byte(*eventsJSON), &list); err != nil || len(list) == 0 {
		return true
	}
	for _, ev := range list {
		if ev == "*" || ev == eventType {
			return true
		}
	}
	return false
}
