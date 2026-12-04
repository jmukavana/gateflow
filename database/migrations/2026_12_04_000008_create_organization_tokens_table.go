package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createOrganizationTokensTable(ctx context.Context) error {
	return schema.Create(ctx, "organization_tokens", func(table *schema.Blueprint) {
		table.ID()
		table.UUID("uuid").Unique()
		table.ForeignID("organization_id").Constrained().CascadeOnDelete()
		table.ForeignID("created_by_user_id").Constrained().References("users").CascadeOnDelete()
		table.String("name")
		table.String("prefix").Unique()
		table.String("token_hash")
		table.Text("scopes").Nullable()
		table.Timestamp("last_used_at").Nullable()
		table.Timestamp("expires_at").Nullable()
		table.Timestamp("revoked_at").Nullable()
		table.Timestamps()

		table.Index("organization_id", "revoked_at")
	})
}
