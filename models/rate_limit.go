package models

import (
	"time"

	"github.com/google/uuid"
)

const (
	AlgoFixedWindow   = "fixed_window"
	AlgoSlidingWindow = "sliding_window"
	AlgoTokenBucket   = "token_bucket"
)

type RateLimitRule struct {
	ID             int64     `json:"id"`
	UUID           uuid.UUID `json:"uuid"`
	OrganizationID int64     `json:"organization_id"`
	ProjectID      *int64    `json:"project_id"`
	APIKeyID       *int64    `json:"api_key_id"`
	EndpointID     *int64    `json:"endpoint_id"`
	Environment    *string   `json:"environment"`
	Algorithm      string    `json:"algorithm" db:",default"`
	MaxRequests    int       `json:"max_requests"`
	WindowSeconds  int       `json:"window_seconds" db:",default"`
	BurstCapacity  *int      `json:"burst_capacity"`
	Priority       int       `json:"priority" db:",default"`
	IsEnabled      bool      `json:"is_enabled" db:",default"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type MonthlyQuota struct {
	ID                 int64     `json:"id"`
	UUID               uuid.UUID `json:"uuid"`
	OrganizationID     int64     `json:"organization_id"`
	APIKeyID           int64     `json:"api_key_id"`
	BillingPeriod      string    `json:"billing_period"`
	QuotaLimit         int64     `json:"quota_limit"`
	UsedCount          int64     `json:"used_count" db:",default"`
	OveragePolicy      string    `json:"overage_policy" db:",default"`
	LastAlertThreshold int       `json:"last_alert_threshold" db:",default"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

type QuotaReservation struct {
	ID             int64     `json:"id"`
	UUID           uuid.UUID `json:"uuid"`
	MonthlyQuotaID int64     `json:"monthly_quota_id"`
	RequestID      string    `json:"request_id"`
	Units          int       `json:"units" db:",default"`
	Status         string    `json:"status" db:",default"`
	CreatedAt      time.Time `json:"created_at"`
}
