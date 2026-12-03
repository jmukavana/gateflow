package actions

import (
	"context"

	"go.laravel.com/queue"

	"app/jobs"
	"app/services/gateway"
)

type QueueUsagePublisher struct{}

func (QueueUsagePublisher) Publish(ctx context.Context, ev gateway.UsageEvent) {
	_ = queue.Dispatch(ctx, jobs.RecordUsageEvent{
		EventID:        ev.EventID,
		RequestID:      ev.RequestID,
		OrganizationID: ev.OrganizationID,
		ProjectID:      ev.ProjectID,
		APIKeyID:       ev.APIKeyID,
		ClientID:       ev.ClientID,
		Method:         ev.Method,
		MatchedRoute:   ev.MatchedRoute,
		StatusCode:     ev.StatusCode,
		UpstreamStatus: ev.UpstreamStatus,
		LatencyMS:      ev.LatencyMS,
		ResponseBytes:  ev.ResponseBytes,
		ErrorCategory:  ev.ErrorCategory,
		Environment:    ev.Environment,
		OccurredAt:     ev.OccurredAt,
	})
}
