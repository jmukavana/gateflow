package models

import (
	"time"

	"github.com/google/uuid"
)

// OrganizationToken authenticates programmatic Control Plane & GitOps requests
// against GateFlow's Management REST API (/api/v1/*).
type OrganizationToken struct {
	ID              int64      `json:"id"`
	UUID            uuid.UUID  `json:"uuid"`
	OrganizationID  int64      `json:"organization_id"`
	CreatedByUserID int64      `json:"created_by_user_id"`
	Name            string     `json:"name"`
	Prefix          string     `json:"prefix"`
	TokenHash       string     `json:"-"`
	Scopes          *string    `json:"scopes"`
	LastUsedAt      *time.Time `json:"last_used_at"`
	ExpiresAt       *time.Time `json:"expires_at"`
	RevokedAt       *time.Time `json:"revoked_at"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}
