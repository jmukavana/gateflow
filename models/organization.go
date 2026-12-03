package models

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

const (
	RoleOwner     = "owner"
	RoleAdmin     = "admin"
	RoleDeveloper = "developer"
	RoleViewer    = "viewer"
)

func RoleRank(role string) int {
	switch role {
	case RoleOwner:
		return 4
	case RoleAdmin:
		return 3
	case RoleDeveloper:
		return 2
	case RoleViewer:
		return 1
	default:
		return 0
	}
}

type Organization struct {
	ID           int64     `json:"id"`
	UUID         uuid.UUID `json:"uuid"`
	Name         string    `json:"name"`
	Slug         string    `json:"slug"`
	OwnerID      int64     `json:"owner_id"`
	BillingEmail *string   `json:"billing_email"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`

	Owner   *User                `json:"owner,omitzero" model:"belongs_to"`
	Members []OrganizationMember `json:"members,omitzero" model:"has_many"`
}

type OrganizationMember struct {
	ID             int64     `json:"id"`
	OrganizationID int64     `json:"organization_id"`
	UserID         int64     `json:"user_id"`
	Role           string    `json:"role"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`

	Organization *Organization `json:"organization,omitzero" model:"belongs_to"`
	User         *User         `json:"user,omitzero" model:"belongs_to"`
}

func MembershipFor(ctx context.Context, orgID, userID int64) (*OrganizationMember, error) {
	member, err := model.Query[OrganizationMember]().
		Where("organization_id", "=", orgID).
		Where("user_id", "=", userID).
		First(ctx)
	if err != nil {
		var notFound *db.NotFoundError
		if errors.As(err, &notFound) {
			return nil, nil
		}
		return nil, err
	}
	return &member, nil
}

func ViewOrganization(ctx context.Context, org *Organization) auth.Ability[User] {
	return func(user *User) error {
		member, err := MembershipFor(ctx, org.ID, user.ID)
		if err != nil {
			return err
		}
		if member == nil {
			return auth.DenyAsNotFound()
		}
		return nil
	}
}

func UpdateOrganization(ctx context.Context, org *Organization) auth.Ability[User] {
	return func(user *User) error {
		member, err := MembershipFor(ctx, org.ID, user.ID)
		if err != nil {
			return err
		}
		if member == nil {
			return auth.DenyAsNotFound()
		}
		return auth.Allow(member.Role == RoleOwner || member.Role == RoleAdmin)
	}
}

func DeleteOrganization(ctx context.Context, org *Organization) auth.Ability[User] {
	return func(user *User) error {
		member, err := MembershipFor(ctx, org.ID, user.ID)
		if err != nil {
			return err
		}
		if member == nil {
			return auth.DenyAsNotFound()
		}
		return auth.Allow(member.Role == RoleOwner)
	}
}

func ManageOrganizationMembers(ctx context.Context, org *Organization) auth.Ability[User] {
	return func(user *User) error {
		member, err := MembershipFor(ctx, org.ID, user.ID)
		if err != nil {
			return err
		}
		if member == nil {
			return auth.DenyAsNotFound()
		}
		return auth.Allow(member.Role == RoleOwner || member.Role == RoleAdmin)
	}
}

func AssignMemberRole(ctx context.Context, org *Organization, target *OrganizationMember, newRole string) auth.Ability[User] {
	return func(user *User) error {
		actor, err := MembershipFor(ctx, org.ID, user.ID)
		if err != nil {
			return err
		}
		if actor == nil {
			return auth.DenyAsNotFound()
		}
		if actor.Role != RoleOwner && actor.Role != RoleAdmin {
			return auth.Deny("Insufficient permissions to change member roles.")
		}
		if actor.Role == RoleAdmin && (RoleRank(target.Role) >= RoleRank(RoleAdmin) || RoleRank(newRole) >= RoleRank(RoleAdmin)) {
			return auth.Deny("Admins cannot modify owners or other admins, or promote to admin/owner.")
		}
		return nil
	}
}

func RemoveOrganizationMember(ctx context.Context, org *Organization, target *OrganizationMember) auth.Ability[User] {
	return func(user *User) error {
		actor, err := MembershipFor(ctx, org.ID, user.ID)
		if err != nil {
			return err
		}
		if actor == nil {
			return auth.DenyAsNotFound()
		}
		if actor.Role != RoleOwner && actor.Role != RoleAdmin {
			return auth.Deny("Insufficient permissions to remove members.")
		}
		if actor.Role == RoleAdmin && RoleRank(target.Role) >= RoleRank(RoleAdmin) {
			return auth.Deny("Admins cannot remove owners or other admins.")
		}
		return nil
	}
}
