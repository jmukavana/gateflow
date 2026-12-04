package jobs

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

// PruneOldAnalytics deletes expired raw request_events in bounded batches to prevent
// PostgreSQL table bloat and long-running lock contention while preserving rollups.
type PruneOldAnalytics struct {
	RetentionDays int
	BatchSize     int
}

func (j PruneOldAnalytics) Handle(ctx context.Context) error {
	days := j.RetentionDays
	if days <= 0 {
		days = 90
	}
	batch := j.BatchSize
	if batch <= 0 {
		batch = 10000
	}

	cutoff := date.Now(ctx).UTC().Add(-time.Duration(days) * 24 * time.Hour)
	for {
		res, err := db.Exec(ctx, `
			DELETE FROM request_events
			WHERE id IN (
				SELECT id FROM request_events
				WHERE occurred_at < ?
				ORDER BY id
				LIMIT ?
			)
		`, cutoff, batch)
		if err != nil {
			return err
		}
		affected, err := res.RowsAffected()
		if err != nil || affected < int64(batch) {
			return err
		}
	}
}
