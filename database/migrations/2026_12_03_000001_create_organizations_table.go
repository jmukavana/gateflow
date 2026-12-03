package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createOrganizationsTables(ctx context.Context) error {
	if err := schema.Create(ctx, "organizations", func(table *schema.Blueprint) {
		table.ID()
		table.UUID("uuid").Unique()
		table.String("name")
		table.String("slug").Unique()
		table.ForeignID("owner_id").References("users").RestrictOnDelete()
		table.String("billing_email").Nullable()
		table.Timestamps()

		table.Index("owner_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "organization_members", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("organization_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.Enum("role", "owner", "admin", "developer", "viewer")
		table.Timestamps()

		table.Unique("organization_id", "user_id")
		table.Index("user_id", "organization_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "invitations", func(table *schema.Blueprint) {
		table.ID()
		table.UUID("uuid").Unique()
		table.ForeignID("organization_id").Constrained().CascadeOnDelete()
		table.ForeignID("invited_by_id").References("users").CascadeOnDelete()
		table.String("email")
		table.Enum("role", "admin", "developer", "viewer")
		table.String("token_hash").Unique()
		table.Timestamp("expires_at")
		table.Timestamp("accepted_at").Nullable()
		table.Timestamps()

		table.Index("organization_id", "email")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "audit_logs", func(table *schema.Blueprint) {
		table.ID()
		table.UUID("uuid").Unique()
		table.ForeignID("organization_id").Nullable().Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Nullable().Constrained().NullOnDelete()
		table.String("action")
		table.String("resource_type")
		table.String("resource_id")
		table.JSONB("metadata").Nullable()
		table.String("ip_address").Nullable()
		table.Timestamp("created_at").UseCurrent()

		table.Index("organization_id", "created_at")
		table.Index("user_id", "created_at")
	})
}
