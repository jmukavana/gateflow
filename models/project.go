package models

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.laravel.com/auth"
)

const (
	EnvDevelopment = "development"
	EnvStaging     = "staging"
	EnvProduction  = "production"

	ProjectActive   = "active"
	ProjectDisabled = "disabled"
)

type Project struct {
	ID                   int64     `json:"id"`
	UUID                 uuid.UUID `json:"uuid"`
	OrganizationID       int64     `json:"organization_id"`
	Name                 string    `json:"name"`
	Slug                 string    `json:"slug"`
	Description          *string   `json:"description"`
	Environment          string    `json:"environment" db:",default"`
	UpstreamBaseURL      string    `json:"upstream_base_url"`
	Status               string    `json:"status" db:",default"`
	TimeoutMS            int       `json:"timeout_ms" db:",default"`
	MaxRetries           int       `json:"max_retries" db:",default"`
	FailOpenOnRedisError bool      `json:"fail_open_on_redis_error" db:",default"`
	CreatedAt            time.Time `json:"created_at"`
	UpdatedAt            time.Time `json:"updated_at"`

	Organization *Organization   `json:"organization,omitzero" model:"belongs_to"`
	Routes       []UpstreamRoute `json:"routes,omitzero" model:"has_many"`
	APIKeys      []APIKey        `json:"api_keys,omitzero" model:"has_many"`
}

type ProjectMember struct {
	ID        int64     `json:"id"`
	ProjectID int64     `json:"project_id"`
	UserID    int64     `json:"user_id"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type ProjectUpstream struct {
	ID              int64     `json:"id"`
	UUID            uuid.UUID `json:"uuid"`
	ProjectID       int64     `json:"project_id"`
	Name            string    `json:"name"`
	URL             string    `json:"url"`
	Weight          int       `json:"weight" db:",default"`
	IsActive        bool      `json:"is_active" db:",default"`
	HealthCheckPath *string   `json:"health_check_path"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type UpstreamService struct {
	ID         int64     `json:"id"`
	UUID       uuid.UUID `json:"uuid"`
	ProjectID  int64     `json:"project_id"`
	Name       string    `json:"name"`
	BaseURL    string    `json:"base_url"`
	TimeoutMS  int       `json:"timeout_ms" db:",default"`
	MaxRetries int       `json:"max_retries" db:",default"`
	Status     string    `json:"status" db:",default"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type UpstreamRoute struct {
	ID                int64     `json:"id"`
	UUID              uuid.UUID `json:"uuid"`
	ProjectID         int64     `json:"project_id"`
	UpstreamServiceID *int64    `json:"upstream_service_id"`
	Method            string    `json:"method"`
	PublicPath        string    `json:"public_path"`
	UpstreamPath      string    `json:"upstream_path"`
	RequiredScopes    *string   `json:"required_scopes"`
	IsEnabled         bool      `json:"is_enabled" db:",default"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

func ViewProject(ctx context.Context, project *Project) auth.Ability[User] {
	return func(user *User) error {
		member, err := MembershipFor(ctx, project.OrganizationID, user.ID)
		if err != nil {
			return err
		}
		if member == nil {
			return auth.DenyAsNotFound()
		}
		return nil
	}
}

func ManageProject(ctx context.Context, project *Project) auth.Ability[User] {
	return func(user *User) error {
		member, err := MembershipFor(ctx, project.OrganizationID, user.ID)
		if err != nil {
			return err
		}
		if member == nil {
			return auth.DenyAsNotFound()
		}
		return auth.Allow(RoleRank(member.Role) >= RoleRank(RoleDeveloper))
	}
}

func DeleteProject(ctx context.Context, project *Project) auth.Ability[User] {
	return func(user *User) error {
		member, err := MembershipFor(ctx, project.OrganizationID, user.ID)
		if err != nil {
			return err
		}
		if member == nil {
			return auth.DenyAsNotFound()
		}
		return auth.Allow(RoleRank(member.Role) >= RoleRank(RoleAdmin))
	}
}
