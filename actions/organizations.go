package actions

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/str"

	"app/models"
)

func CreateOrganization(ctx context.Context, owner *models.User, name string, billingEmail *string, ip string) (models.Organization, error) {
	var org models.Organization
	slug := fmt.Sprintf("%s-%s", str.Slug(name), strings.Split(uuid.NewString(), "-")[0])

	err := db.Transaction(ctx, func(ctx context.Context) error {
		org = models.Organization{
			UUID:         uuid.New(),
			Name:         name,
			Slug:         slug,
			OwnerID:      owner.ID,
			BillingEmail: billingEmail,
		}
		if err := model.Create(ctx, &org); err != nil {
			return fmt.Errorf("create organization: %w", err)
		}

		member := models.OrganizationMember{
			OrganizationID: org.ID,
			UserID:         owner.ID,
			Role:           models.RoleOwner,
		}
		if err := model.Create(ctx, &member); err != nil {
			return fmt.Errorf("create owner membership: %w", err)
		}

		return RecordAuditLog(ctx, &org.ID, &owner.ID, "organization.created", "organization", org.UUID.String(), map[string]any{"name": org.Name}, ip)
	})
	return org, err
}

func CreateInvitation(ctx context.Context, org *models.Organization, invitedBy *models.User, email, role, ip string) (models.Invitation, string, error) {
	rawBytes := make([]byte, 32)
	if _, err := rand.Read(rawBytes); err != nil {
		return models.Invitation{}, "", fmt.Errorf("generate invitation token: %w", err)
	}
	rawToken := hex.EncodeToString(rawBytes)
	tokenHash := HashToken(rawToken)

	inv := models.Invitation{
		UUID:           uuid.New(),
		OrganizationID: org.ID,
		InvitedByID:    invitedBy.ID,
		Email:          strings.ToLower(strings.TrimSpace(email)),
		Role:           role,
		TokenHash:      tokenHash,
		ExpiresAt:      date.Now(ctx).Add(7 * 24 * time.Hour),
	}
	if err := model.Create(ctx, &inv); err != nil {
		return models.Invitation{}, "", fmt.Errorf("create invitation: %w", err)
	}

	_ = RecordAuditLog(ctx, &org.ID, &invitedBy.ID, "invitation.created", "invitation", inv.UUID.String(), map[string]any{"email": inv.Email, "role": role}, ip)
	return inv, rawToken, nil
}

func AcceptInvitation(ctx context.Context, user *models.User, rawToken, ip string) (models.Organization, error) {
	tokenHash := HashToken(rawToken)
	inv, err := model.Query[models.Invitation]().
		Where("token_hash", "=", tokenHash).
		WhereNull("accepted_at").
		First(ctx)
	if err != nil {
		return models.Organization{}, err
	}

	if date.Now(ctx).After(inv.ExpiresAt) {
		return models.Organization{}, fmt.Errorf("invitation expired")
	}
	if !strings.EqualFold(user.Email, inv.Email) {
		return models.Organization{}, fmt.Errorf("invitation email mismatch")
	}

	var org models.Organization
	err = db.Transaction(ctx, func(ctx context.Context) error {
		now := date.Now(ctx)
		inv.AcceptedAt = &now
		if err := model.Save(ctx, &inv); err != nil {
			return err
		}

		existing, err := models.MembershipFor(ctx, inv.OrganizationID, user.ID)
		if err != nil {
			return err
		}
		if existing == nil {
			member := models.OrganizationMember{
				OrganizationID: inv.OrganizationID,
				UserID:         user.ID,
				Role:           inv.Role,
			}
			if err := model.Create(ctx, &member); err != nil {
				return err
			}
		}

		org, err = model.Find[models.Organization](ctx, inv.OrganizationID)
		if err != nil {
			return err
		}

		return RecordAuditLog(ctx, &org.ID, &user.ID, "invitation.accepted", "invitation", inv.UUID.String(), map[string]any{"role": inv.Role}, ip)
	})
	return org, err
}

func RecordAuditLog(ctx context.Context, orgID, userID *int64, action, resourceType, resourceID string, meta map[string]any, ip string) error {
	var metaJSON *string
	if len(meta) > 0 {
		raw, err := json.Marshal(meta)
		if err == nil {
			s := string(raw)
			metaJSON = &s
		}
	}
	var ipPtr *string
	if ip != "" {
		ipPtr = &ip
	}

	entry := models.AuditLog{
		UUID:           uuid.New(),
		OrganizationID: orgID,
		UserID:         userID,
		Action:         action,
		ResourceType:   resourceType,
		ResourceID:     resourceID,
		Metadata:       metaJSON,
		IPAddress:      ipPtr,
	}
	return model.Create(ctx, &entry)
}

func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
