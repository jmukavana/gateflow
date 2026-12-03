package models

import (
	"time"

	"github.com/google/uuid"
)

type WebhookEndpoint struct {
	ID              int64     `json:"id"`
	UUID            uuid.UUID `json:"uuid"`
	OrganizationID  int64     `json:"organization_id"`
	ProjectID       *int64    `json:"project_id"`
	URL             string    `json:"url"`
	Description     *string   `json:"description"`
	SecretEncrypted string    `json:"-"`
	SecretPrefix    string    `json:"secret_prefix"`
	Events          *string   `json:"events"`
	IsEnabled       bool      `json:"is_enabled" db:",default"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type WebhookDelivery struct {
	ID                int64      `json:"id"`
	UUID              uuid.UUID  `json:"uuid"`
	WebhookEndpointID int64      `json:"webhook_endpoint_id"`
	EventID           uuid.UUID  `json:"event_id"`
	EventType         string     `json:"event_type"`
	Payload           string     `json:"payload"`
	Status            string     `json:"status" db:",default"`
	Attempts          int        `json:"attempts" db:",default"`
	HTTPStatus        *int       `json:"http_status"`
	ResponseBody      *string    `json:"response_body"`
	ErrorMessage      *string    `json:"error_message"`
	NextRetryAt       *time.Time `json:"next_retry_at"`
	DeliveredAt       *time.Time `json:"delivered_at"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

type NotificationPreference struct {
	ID             int64     `json:"id"`
	OrganizationID int64     `json:"organization_id"`
	UserID         int64     `json:"user_id"`
	EmailEnabled   bool      `json:"email_enabled" db:",default"`
	WebhookEnabled bool      `json:"webhook_enabled" db:",default"`
	Thresholds     *string   `json:"thresholds"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type NotificationLog struct {
	ID               int64     `json:"id"`
	UUID             uuid.UUID `json:"uuid"`
	OrganizationID   int64     `json:"organization_id"`
	APIKeyID         *int64    `json:"api_key_id"`
	Channel          string    `json:"channel"`
	EventType        string    `json:"event_type"`
	Recipient        string    `json:"recipient"`
	ThresholdPercent *int      `json:"threshold_percent"`
	BillingPeriod    *string   `json:"billing_period"`
	Status           string    `json:"status" db:",default"`
	CreatedAt        time.Time `json:"created_at"`
}
