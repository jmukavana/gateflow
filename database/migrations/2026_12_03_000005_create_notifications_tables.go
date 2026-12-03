package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createNotificationsTables(ctx context.Context) error {
	if err := schema.Create(ctx, "webhook_endpoints", func(table *schema.Blueprint) {
		table.ID()
		table.UUID("uuid").Unique()
		table.ForeignID("organization_id").Constrained().CascadeOnDelete()
		table.ForeignID("project_id").Nullable().Constrained().CascadeOnDelete()
		table.String("url")
		table.String("description").Nullable()
		table.String("secret_encrypted")
		table.String("secret_prefix").Length(24)
		table.JSONB("events").Nullable()
		table.Boolean("is_enabled").Default(true)
		table.Timestamps()

		table.Index("organization_id", "is_enabled")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "webhook_deliveries", func(table *schema.Blueprint) {
		table.ID()
		table.UUID("uuid").Unique()
		table.ForeignID("webhook_endpoint_id").Constrained().CascadeOnDelete()
		table.UUID("event_id")
		table.String("event_type")
		table.JSONB("payload")
		table.Enum("status", "pending", "delivered", "failed").Default("pending")
		table.Integer("attempts").Default(0)
		table.Integer("http_status").Nullable()
		table.Text("response_body").Nullable()
		table.Text("error_message").Nullable()
		table.Timestamp("next_retry_at").Nullable()
		table.Timestamp("delivered_at").Nullable()
		table.Timestamps()

		table.Index("webhook_endpoint_id", "status")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "notification_preferences", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("organization_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.Boolean("email_enabled").Default(true)
		table.Boolean("webhook_enabled").Default(true)
		table.JSONB("thresholds").Nullable()
		table.Timestamps()

		table.Unique("organization_id", "user_id")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "notification_logs", func(table *schema.Blueprint) {
		table.ID()
		table.UUID("uuid").Unique()
		table.ForeignID("organization_id").Constrained().CascadeOnDelete()
		table.ForeignID("api_key_id").Nullable().Constrained().CascadeOnDelete()
		table.Enum("channel", "email", "webhook")
		table.String("event_type")
		table.String("recipient")
		table.Integer("threshold_percent").Nullable()
		table.String("billing_period").Nullable()
		table.Enum("status", "sent", "failed").Default("sent")
		table.Timestamp("created_at").UseCurrent()

		table.Index("organization_id", "created_at")
	})
}
