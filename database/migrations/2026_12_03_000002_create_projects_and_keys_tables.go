package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createProjectsAndKeysTables(ctx context.Context) error {
	if err := schema.Create(ctx, "plans", func(table *schema.Blueprint) {
		table.ID()
		table.UUID("uuid").Unique()
		table.String("name").Unique()
		table.String("slug").Unique()
		table.Integer("max_projects").Default(3)
		table.Integer("max_api_keys").Default(5)
		table.Integer("requests_per_minute").Default(60)
		table.BigInteger("monthly_quota").Default(10000)
		table.Integer("max_concurrency").Default(5)
		table.JSONB("features").Nullable()
		table.Boolean("is_active").Default(true)
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "subscriptions", func(table *schema.Blueprint) {
		table.ID()
		table.UUID("uuid").Unique()
		table.ForeignID("organization_id").Constrained().CascadeOnDelete()
		table.ForeignID("plan_id").Constrained().RestrictOnDelete()
		table.Enum("status", "active", "canceled", "past_due").Default("active")
		table.String("provider").Default("manual")
		table.String("external_id").Nullable()
		table.Timestamp("current_period_start")
		table.Timestamp("current_period_end")
		table.Timestamps()

		table.Index("organization_id", "status")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "projects", func(table *schema.Blueprint) {
		table.ID()
		table.UUID("uuid").Unique()
		table.ForeignID("organization_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.String("slug").Unique()
		table.Text("description").Nullable()
		table.Enum("environment", "development", "staging", "production").Default("development")
		table.String("upstream_base_url")
		table.Enum("status", "active", "disabled").Default("active")
		table.Integer("timeout_ms").Default(10000)
		table.Integer("max_retries").Default(2)
		table.Timestamps()

		table.Index("organization_id", "status")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "project_members", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("project_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.Enum("role", "admin", "developer", "viewer")
		table.Timestamps()

		table.Unique("project_id", "user_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "upstream_services", func(table *schema.Blueprint) {
		table.ID()
		table.UUID("uuid").Unique()
		table.ForeignID("project_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.String("base_url")
		table.Integer("timeout_ms").Default(10000)
		table.Integer("max_retries").Default(2)
		table.Enum("status", "active", "disabled").Default("active")
		table.Timestamps()

		table.Index("project_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "upstream_routes", func(table *schema.Blueprint) {
		table.ID()
		table.UUID("uuid").Unique()
		table.ForeignID("project_id").Constrained().CascadeOnDelete()
		table.ForeignID("upstream_service_id").Nullable().Constrained().CascadeOnDelete()
		table.Enum("method", "GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS")
		table.String("public_path")
		table.String("upstream_path")
		table.JSONB("required_scopes").Nullable()
		table.Boolean("is_enabled").Default(true)
		table.Timestamps()

		table.Unique("project_id", "method", "public_path")
		table.Index("project_id", "is_enabled")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "api_key_clients", func(table *schema.Blueprint) {
		table.ID()
		table.UUID("uuid").Unique()
		table.ForeignID("organization_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.String("contact_email").Nullable()
		table.String("external_ref").Nullable()
		table.Timestamps()

		table.Index("organization_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "api_keys", func(table *schema.Blueprint) {
		table.ID()
		table.UUID("uuid").Unique()
		table.ForeignID("organization_id").Constrained().CascadeOnDelete()
		table.ForeignID("project_id").Constrained().CascadeOnDelete()
		table.ForeignID("client_id").Nullable().References("api_key_clients").NullOnDelete()
		table.ForeignID("plan_id").Nullable().Constrained().NullOnDelete()
		table.String("name")
		table.Enum("environment", "live", "test").Default("live")
		table.String("prefix").Unique()
		table.String("secret_hash")
		table.BigInteger("monthly_quota").Nullable()
		table.Integer("rate_limit_rpm").Nullable()
		table.Timestamp("expires_at").Nullable()
		table.Timestamp("last_used_at").Nullable()
		table.Timestamp("revoked_at").Nullable()
		table.ForeignID("rotated_from_id").Nullable().References("api_keys").NullOnDelete()
		table.Timestamps()

		table.Index("project_id", "revoked_at")
		table.Index("organization_id")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "api_key_scopes", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("api_key_id").Constrained().CascadeOnDelete()
		table.String("scope")
		table.Timestamp("created_at").UseCurrent()

		table.Unique("api_key_id", "scope")
	})
}
