package jobs

var All = []any{
	RecordUsageEvent{},
	DeliverWebhook{},
	CheckExpiringAPIKeys{},
	SendUpstreamFailureAlert{},
	PruneOldAnalytics{},
}
