package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createRateLimitsAndQuotasTables(ctx context.Context) error {
	if err := schema.Create(ctx, "rate_limit_rules", func(table *schema.Blueprint) {
		table.ID()
		table.UUID("uuid").Unique()
		table.ForeignID("organization_id").Constrained().CascadeOnDelete()
		table.ForeignID("project_id").Nullable().Constrained().CascadeOnDelete()
		table.ForeignID("api_key_id").Nullable().Constrained().CascadeOnDelete()
		table.ForeignID("endpoint_id").Nullable().References("upstream_routes").CascadeOnDelete()
		table.String("environment").Nullable()
		table.Enum("algorithm", "fixed_window", "sliding_window", "token_bucket").Default("sliding_window")
		table.Integer("max_requests")
		table.Integer("window_seconds").Default(60)
		table.Integer("burst_capacity").Nullable()
		table.Integer("priority").Default(0)
		table.Boolean("is_enabled").Default(true)
		table.Timestamps()

		table.Index("organization_id", "is_enabled")
		table.Index("project_id", "is_enabled")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "monthly_quotas", func(table *schema.Blueprint) {
		table.ID()
		table.UUID("uuid").Unique()
		table.ForeignID("organization_id").Constrained().CascadeOnDelete()
		table.ForeignID("api_key_id").Constrained().CascadeOnDelete()
		table.String("billing_period")
		table.BigInteger("quota_limit")
		table.BigInteger("used_count").Default(0)
		table.Enum("overage_policy", "block", "allow").Default("block")
		table.Integer("last_alert_threshold").Default(0)
		table.Timestamps()

		table.Unique("api_key_id", "billing_period")
		table.Index("organization_id", "billing_period")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "quota_reservations", func(table *schema.Blueprint) {
		table.ID()
		table.UUID("uuid").Unique()
		table.ForeignID("monthly_quota_id").Constrained().CascadeOnDelete()
		table.String("request_id").Unique()
		table.Integer("units").Default(1)
		table.Enum("status", "reserved", "committed", "released").Default("reserved")
		table.Timestamp("created_at").UseCurrent()

		table.Index("monthly_quota_id", "status")
	})
}
