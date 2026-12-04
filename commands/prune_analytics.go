package commands

import (
	"context"
	"fmt"

	"go.laravel.com/console"

	"app/jobs"
)

// PruneAnalytics removes raw request_events older than 90 days in bounded batches.
type PruneAnalytics struct{}

func (*PruneAnalytics) Name() string { return "analytics:prune" }
func (*PruneAnalytics) Description() string {
	return "Prune raw request_events older than 90 days in bounded batches"
}

func (*PruneAnalytics) Run(ctx context.Context, c *console.Console) error {
	if err := (jobs.PruneOldAnalytics{RetentionDays: 90, BatchSize: 10000}).Handle(ctx); err != nil {
		return fmt.Errorf("prune analytics: %w", err)
	}
	c.Info("Pruned expired raw request_events older than 90 days.")
	return nil
}
