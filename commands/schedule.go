package commands

import (
	"context"

	"go.laravel.com/schedule"

	"app/jobs"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Job(jobs.CheckExpiringAPIKeys{WindowHours: 72}).Hourly()
	s.Job(jobs.PruneOldAnalytics{RetentionDays: 90, BatchSize: 10000}).Daily()
}
