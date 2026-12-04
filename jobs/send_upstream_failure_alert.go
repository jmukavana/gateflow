package jobs

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"go.laravel.com/date"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/mails"
	"app/models"
)

// SendUpstreamFailureAlert notifies organization billing contacts and subscribed
// webhooks when a project's upstream circuit breaker transitions to open.
type SendUpstreamFailureAlert struct {
	OrganizationID int64
	ProjectID      int64
	ProjectName    string
	UpstreamHost   string
	ErrorSummary   string
}

func (j SendUpstreamFailureAlert) Handle(ctx context.Context) error {
	org, err := model.Find[models.Organization](ctx, j.OrganizationID)
	if err != nil {
		return nil
	}

	emailEnabled, webhookEnabled := resolveOrgNotificationChannels(ctx, org.ID)

	if emailEnabled && org.BillingEmail != nil && *org.BillingEmail != "" {
		_ = mail.To(mail.Addr(*org.BillingEmail)).Send(ctx, mails.UpstreamRepeatedFailures{
			OrganizationName: org.Name,
			ProjectName:      j.ProjectName,
			UpstreamHost:     j.UpstreamHost,
			ErrorSummary:     j.ErrorSummary,
		})
		_ = model.Create(ctx, &models.NotificationLog{
			UUID:           uuid.New(),
			OrganizationID: org.ID,
			Channel:        "email",
			EventType:      "upstream.circuit_opened",
			Recipient:      *org.BillingEmail,
			Status:         "sent",
		})
	}

	if !webhookEnabled {
		return nil
	}

	endpoints, err := model.Query[models.WebhookEndpoint]().
		Where("organization_id", "=", org.ID).
		Where("is_enabled", "=", true).
		Get(ctx)
	if err != nil || len(endpoints) == 0 {
		return nil
	}

	payloadBytes, _ := json.Marshal(map[string]any{
		"event_id":        uuid.NewString(),
		"event_type":      "upstream.circuit_opened",
		"organization_id": org.UUID.String(),
		"project_id":      j.ProjectID,
		"project_name":    j.ProjectName,
		"upstream_host":   j.UpstreamHost,
		"error_summary":   j.ErrorSummary,
		"timestamp":       date.Now(ctx).UTC().Format(time.RFC3339),
	})

	for _, ep := range endpoints {
		if ep.ProjectID != nil && *ep.ProjectID != j.ProjectID {
			continue
		}
		if !endpointSubscribesTo(ep.Events, "upstream.circuit_opened") {
			continue
		}
		del := models.WebhookDelivery{
			UUID:              uuid.New(),
			WebhookEndpointID: ep.ID,
			EventID:           uuid.New(),
			EventType:         "upstream.circuit_opened",
			Payload:           string(payloadBytes),
			Status:            "pending",
		}
		if err := model.Create(ctx, &del); err == nil {
			_, _ = queue.Dispatch(ctx, DeliverWebhook{DeliveryID: del.ID})
		}
	}

	return nil
}
