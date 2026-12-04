package mails

import (
	"fmt"
	"time"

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

type APIKeyCreated struct {
	OrganizationName string
	ProjectName      string
	KeyName          string
	KeyPrefix        string
	Environment      string
}

func (m APIKeyCreated) Build() mail.Message {
	return mail.Message{
		Subject: fmt.Sprintf("[GateFlow] New API key created: %s", m.KeyName),
		Text: fmt.Sprintf(
			"A new API key was created in %s.\n\nProject: %s\nKey Name: %s\nPrefix: %s\nEnvironment: %s\n\nIf you did not authorize this action, revoke the key immediately.",
			m.OrganizationName, m.ProjectName, m.KeyName, m.KeyPrefix, m.Environment,
		),
	}
}

type APIKeyRevoked struct {
	OrganizationName string
	ProjectName      string
	KeyName          string
	KeyPrefix        string
}

func (m APIKeyRevoked) Build() mail.Message {
	return mail.Message{
		Subject: fmt.Sprintf("[GateFlow] API key revoked: %s", m.KeyName),
		Text: fmt.Sprintf(
			"An API key was revoked in %s and can no longer authenticate gateway requests.\n\nProject: %s\nKey Name: %s\nPrefix: %s",
			m.OrganizationName, m.ProjectName, m.KeyName, m.KeyPrefix,
		),
	}
}

type APIKeyExpiringSoon struct {
	OrganizationName string
	KeyName          string
	KeyPrefix        string
	ExpiresAt        time.Time
}

func (m APIKeyExpiringSoon) Build() mail.Message {
	return mail.Message{
		Subject: fmt.Sprintf("[GateFlow] API key expiring soon: %s", m.KeyName),
		Text: fmt.Sprintf(
			"Organization: %s\nAPI Key: %s (%s)\nExpires At: %s UTC\n\nRotate this key before expiration to avoid client downtime.",
			m.OrganizationName, m.KeyName, m.KeyPrefix, m.ExpiresAt.UTC().Format(time.RFC3339),
		),
	}
}

type UpstreamRepeatedFailures struct {
	OrganizationName string
	ProjectName      string
	UpstreamHost     string
	ErrorSummary     string
}

func (m UpstreamRepeatedFailures) Build() mail.Message {
	return mail.Message{
		Subject: fmt.Sprintf("[GateFlow] Upstream circuit opened for %s", m.ProjectName),
		Text: fmt.Sprintf(
			"Organization: %s\nProject: %s\nUpstream Host: %s\nDetails: %s\n\nThe circuit breaker has temporarily opened to protect downstream traffic.",
			m.OrganizationName, m.ProjectName, m.UpstreamHost, m.ErrorSummary,
		),
	}
}
