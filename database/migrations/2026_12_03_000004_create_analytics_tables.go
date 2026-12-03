package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAnalyticsTables(ctx context.Context) error {
	if err := schema.Create(ctx, "request_events", func(table *schema.Blueprint) {
		table.ID()
		table.UUID("event_id").Unique()
		table.String("request_id")
		table.ForeignID("organization_id").Constrained().CascadeOnDelete()
		table.ForeignID("project_id").Constrained().CascadeOnDelete()
		table.ForeignID("api_key_id").Constrained().CascadeOnDelete()
		table.BigInteger("client_id").Nullable()
		table.String("method").Length(16)
		table.String("matched_route")
		table.Integer("status_code")
		table.Integer("upstream_status").Default(0)
		table.BigInteger("latency_ms")
		table.BigInteger("response_bytes").Default(0)
		table.String("error_category").Default("")
		table.String("environment").Length(32)
		table.Timestamp("occurred_at")
		table.Timestamp("created_at").UseCurrent()

		table.Index("organization_id", "occurred_at")
		table.Index("project_id", "occurred_at")
		table.Index("api_key_id", "occurred_at")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "endpoint_metrics", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("organization_id").Constrained().CascadeOnDelete()
		table.ForeignID("project_id").Constrained().CascadeOnDelete()
		table.Timestamp("bucket_hour")
		table.String("method").Length(16)
		table.String("matched_route")
		table.BigInteger("total_requests").Default(0)
		table.BigInteger("success_requests").Default(0)
		table.BigInteger("failed_requests").Default(0)
		table.BigInteger("total_latency_ms").Default(0)
		table.BigInteger("max_latency_ms").Default(0)
		table.Timestamp("updated_at").UseCurrent()

		table.Unique("project_id", "bucket_hour", "method", "matched_route")
		table.Index("organization_id", "bucket_hour")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "usage_aggregates", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("organization_id").Constrained().CascadeOnDelete()
		table.ForeignID("project_id").Constrained().CascadeOnDelete()
		table.ForeignID("api_key_id").Constrained().CascadeOnDelete()
		table.Date("bucket_date")
		table.BigInteger("total_requests").Default(0)
		table.BigInteger("success_requests").Default(0)
		table.BigInteger("failed_requests").Default(0)
		table.BigInteger("total_latency_ms").Default(0)
		table.Timestamp("updated_at").UseCurrent()

		table.Unique("api_key_id", "bucket_date")
		table.Index("organization_id", "bucket_date")
	})
}
