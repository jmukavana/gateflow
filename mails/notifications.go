package mails

import (
	"fmt"

	"go.laravel.com/mail"
)

type QuotaThresholdReached struct {
	OrganizationName string
	APIKeyName       string
	BillingPeriod    string
	ThresholdPercent int
	UsedCount        int64
	QuotaLimit       int64
}

func (m QuotaThresholdReached) Build() mail.Message {
	return mail.Message{
		Subject: fmt.Sprintf("[GateFlow] %s reached %d%% of monthly API quota", m.APIKeyName, m.ThresholdPercent),
		Text: fmt.Sprintf(
			"Organization: %s\nAPI Key: %s\nBilling Period: %s (UTC)\nUsage: %d / %d (%d%%)\n\nPlease review your quota or upgrade your plan in GateFlow.",
			m.OrganizationName, m.APIKeyName, m.BillingPeriod, m.UsedCount, m.QuotaLimit, m.ThresholdPercent,
		),
	}
}
