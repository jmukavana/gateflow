package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addEnterpriseWave3Features(ctx context.Context) error {
	if err := schema.Alter(ctx, "api_keys", func(table *schema.Blueprint) {
		table.Text("allowed_cidrs").Nullable()
		table.Integer("pepper_version").Default(1)
	}); err != nil {
		return err
	}

	if err := schema.Alter(ctx, "audit_logs", func(table *schema.Blueprint) {
		table.String("prev_hash").Nullable()
		table.String("entry_hash").Nullable()
		table.Index("organization_id", "id")
	}); err != nil {
		return err
	}

	if err := schema.Alter(ctx, "projects", func(table *schema.Blueprint) {
		table.Boolean("fail_open_on_redis_error").Default(false)
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "project_upstreams", func(table *schema.Blueprint) {
		table.ID()
		table.UUID("uuid").Unique()
		table.ForeignID("project_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.String("url")
		table.Integer("weight").Default(100)
		table.Boolean("is_active").Default(true)
		table.String("health_check_path").Nullable()
		table.Timestamps()

		table.Index("project_id", "is_active")
	})
}
