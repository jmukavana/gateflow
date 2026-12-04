package jobs

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"

	"app/mails"
	"app/models"
)

type CheckExpiringAPIKeys struct {
	WindowHours int
}

func (j CheckExpiringAPIKeys) Handle(ctx context.Context) error {
	hours := j.WindowHours
	if hours <= 0 {
		hours = 72
	}

	now := date.Now(ctx).UTC()
	cutoff := now.Add(time.Duration(hours) * time.Hour)

	keys, err := model.Query[models.APIKey]().
		WhereNull("revoked_at").
		WhereNotNull("expires_at").
		Where("expires_at", ">", now).
		Where("expires_at", "<=", cutoff).
		Get(ctx)
	if err != nil {
		return err
	}

	for _, key := range keys {
		// Avoid re-notifying for the same key within 24 hours
		recentCount, err := db.SelectOne[int64](ctx, `
			SELECT COUNT(*) FROM notification_logs
			WHERE api_key_id = ? AND event_type = 'api_key.expiring_soon'
			AND created_at > ?
		`, key.ID, now.Add(-24*time.Hour))
		if err != nil || recentCount > 0 {
			continue
		}

		org, err := model.Find[models.Organization](ctx, key.OrganizationID)
		if err != nil || org.BillingEmail == nil || *org.BillingEmail == "" {
			continue
		}

		_ = mail.To(mail.Addr(*org.BillingEmail)).Send(ctx, mails.APIKeyExpiringSoon{
			OrganizationName: org.Name,
			KeyName:          key.Name,
			KeyPrefix:        key.Prefix,
			ExpiresAt:        *key.ExpiresAt,
		})

		_ = model.Create(ctx, &models.NotificationLog{
			UUID:           uuid.New(),
			OrganizationID: org.ID,
			APIKeyID:       &key.ID,
			Channel:        "email",
			EventType:      "api_key.expiring_soon",
			Recipient:      *org.BillingEmail,
			Status:         "sent",
		})
	}

	_, _ = db.Exec(ctx, `DELETE FROM idempotency_keys WHERE expires_at < ?`, now)
	return nil
}
