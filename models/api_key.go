package models

import (
	"time"

	"github.com/google/uuid"
)

type APIKeyClient struct {
	ID             int64     `json:"id"`
	UUID           uuid.UUID `json:"uuid"`
	OrganizationID int64     `json:"organization_id"`
	Name           string    `json:"name"`
	ContactEmail   *string   `json:"contact_email"`
	ExternalRef    *string   `json:"external_ref"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type APIKey struct {
	ID             int64      `json:"id"`
	UUID           uuid.UUID  `json:"uuid"`
	OrganizationID int64      `json:"organization_id"`
	ProjectID      int64      `json:"project_id"`
	ClientID       *int64     `json:"client_id"`
	PlanID         *int64     `json:"plan_id"`
	Name           string     `json:"name"`
	Environment    string     `json:"environment" db:",default"`
	Prefix         string     `json:"prefix"`
	SecretHash     string     `json:"-"`
	AllowedCIDRs   *string    `json:"allowed_cidrs" db:"allowed_cidrs"`
	PepperVersion  int        `json:"pepper_version" db:",default"`
	MonthlyQuota   *int64     `json:"monthly_quota"`
	RateLimitRPM   *int       `json:"rate_limit_rpm"`
	ExpiresAt      *time.Time `json:"expires_at"`
	LastUsedAt     *time.Time `json:"last_used_at"`
	RevokedAt      *time.Time `json:"revoked_at"`
	RotatedFromID  *int64     `json:"rotated_from_id"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`

	Scopes  []APIKeyScope `json:"scopes,omitzero" model:"has_many"`
	Project *Project      `json:"project,omitzero" model:"belongs_to"`
	Plan    *Plan         `json:"plan,omitzero" model:"belongs_to"`
	Client  *APIKeyClient `json:"client,omitzero" model:"belongs_to"`
}

type APIKeyScope struct {
	ID        int64     `json:"id"`
	APIKeyID  int64     `json:"api_key_id"`
	Scope     string    `json:"scope"`
	CreatedAt time.Time `json:"created_at"`
}
