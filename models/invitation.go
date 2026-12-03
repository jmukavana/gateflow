package models

import (
	"time"

	"github.com/google/uuid"
)

type Invitation struct {
	ID             int64      `json:"id"`
	UUID           uuid.UUID  `json:"uuid"`
	OrganizationID int64      `json:"organization_id"`
	InvitedByID    int64      `json:"invited_by_id"`
	Email          string     `json:"email"`
	Role           string     `json:"role"`
	TokenHash      string     `json:"-"`
	ExpiresAt      time.Time  `json:"expires_at"`
	AcceptedAt     *time.Time `json:"accepted_at"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`

	Organization *Organization `json:"organization,omitzero" model:"belongs_to"`
	InvitedBy    *User         `json:"invited_by,omitzero" model:"belongs_to"`
}
