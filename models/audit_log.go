package models

import (
	"time"

	"github.com/google/uuid"
)

type AuditLog struct {
	ID             int64     `json:"id"`
	UUID           uuid.UUID `json:"uuid"`
	OrganizationID *int64    `json:"organization_id"`
	UserID         *int64    `json:"user_id"`
	Action         string    `json:"action"`
	ResourceType   string    `json:"resource_type"`
	ResourceID     string    `json:"resource_id"`
	Metadata       *string   `json:"metadata"`
	IPAddress      *string   `json:"ip_address"`
	PrevHash       *string   `json:"prev_hash"`
	EntryHash      *string   `json:"entry_hash"`
	CreatedAt      time.Time `json:"created_at"`
}
