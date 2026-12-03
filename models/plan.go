package models

import (
	"time"

	"github.com/google/uuid"
)

type Plan struct {
	ID                int64     `json:"id"`
	UUID              uuid.UUID `json:"uuid"`
	Name              string    `json:"name"`
	Slug              string    `json:"slug"`
	MaxProjects       int       `json:"max_projects" db:",default"`
	MaxAPIKeys        int       `json:"max_api_keys" db:",default"`
	RequestsPerMinute int       `json:"requests_per_minute" db:",default"`
	MonthlyQuota      int64     `json:"monthly_quota" db:",default"`
	MaxConcurrency    int       `json:"max_concurrency" db:",default"`
	Features          *string   `json:"features"`
	IsActive          bool      `json:"is_active" db:",default"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

type Subscription struct {
	ID                 int64     `json:"id"`
	UUID               uuid.UUID `json:"uuid"`
	OrganizationID     int64     `json:"organization_id"`
	PlanID             int64     `json:"plan_id"`
	Status             string    `json:"status" db:",default"`
	Provider           string    `json:"provider" db:",default"`
	ExternalID         *string   `json:"external_id"`
	CurrentPeriodStart time.Time `json:"current_period_start"`
	CurrentPeriodEnd   time.Time `json:"current_period_end"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`

	Plan *Plan `json:"plan,omitzero" model:"belongs_to"`
}
