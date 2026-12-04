package tenant

import (
	"context"
	"strconv"

	"go.laravel.com/db"
)

// WithOrgRLS runs fn inside a PostgreSQL transaction scoped to orgID via
// `SET LOCAL app.current_org_id`, enabling database-enforced Row-Level Security (RLS)
// defense-in-depth when PostgreSQL RLS policies are active (see database/rls_policies.sql).
func WithOrgRLS(ctx context.Context, orgID int64, fn func(ctx context.Context) error) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Exec(ctx, `SELECT set_config('app.current_org_id', ?, true)`, strconv.FormatInt(orgID, 10)); err != nil {
			return err
		}
		return fn(ctx)
	})
}
