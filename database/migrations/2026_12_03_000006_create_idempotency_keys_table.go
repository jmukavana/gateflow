package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createIdempotencyKeysTable(ctx context.Context) error {
	return schema.Create(ctx, "idempotency_keys", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("organization_id").Constrained().CascadeOnDelete()
		table.ForeignID("api_key_id").Constrained().CascadeOnDelete()
		table.String("key")
		table.String("request_hash")
		table.Integer("response_status")
		table.Text("response_body").Nullable()
		table.Timestamp("expires_at")
		table.Timestamp("created_at").UseCurrent()

		table.Unique("api_key_id", "key")
		table.Index("expires_at")
	})
}
