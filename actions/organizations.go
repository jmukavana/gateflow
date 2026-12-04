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

const auditGenesisHash = "genesis"

type AuditChainReport struct {
	Valid       bool  `json:"valid"`
	Checked     int   `json:"checked"`
	BrokenLogID int64 `json:"broken_log_id,omitempty"`
}

// ComputeAuditEntryHash computes the deterministic SHA-256 hash linking an audit log entry
// to the previous entry in its organization's tamper-evident hash chain.
func ComputeAuditEntryHash(prevHash string, orgID, userID *int64, action, resourceType, resourceID string, meta, ip *string) string {
	var o, u int64
	if orgID != nil {
		o = *orgID
	}
	if userID != nil {
		u = *userID
	}
	var m, addr string
	if meta != nil {
		m = canonicalizeAuditJSON(*meta)
	}
	if ip != nil {
		addr = *ip
	}
	payload := fmt.Sprintf("%s|%d|%d|%s|%s|%s|%s|%s", prevHash, o, u, action, resourceType, resourceID, m, addr)
	sum := sha256.Sum256([]byte(payload))
	return hex.EncodeToString(sum[:])
}

// canonicalizeAuditJSON normalizes JSON formatting so hashes remain identical after
// PostgreSQL JSONB storage (which alters whitespace and key ordering).
func canonicalizeAuditJSON(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	var v any
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return raw
	}
	norm, err := json.Marshal(v)
	if err != nil {
		return raw
	}
	return string(norm)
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

	prevHash := auditGenesisHash
	if orgID != nil {
		if latest, err := model.Query[models.AuditLog]().
			Where("organization_id", "=", *orgID).
			OrderByDesc("id").
			First(ctx); err == nil && latest.EntryHash != nil && *latest.EntryHash != "" {
			prevHash = *latest.EntryHash
		}
	}

	entryHash := ComputeAuditEntryHash(prevHash, orgID, userID, action, resourceType, resourceID, metaJSON, ipPtr)
	prevCopy := prevHash
	entryCopy := entryHash

	entry := models.AuditLog{
		UUID:           uuid.New(),
		OrganizationID: orgID,
		UserID:         userID,
		Action:         action,
		ResourceType:   resourceType,
		ResourceID:     resourceID,
		Metadata:       metaJSON,
		IPAddress:      ipPtr,
		PrevHash:       &prevCopy,
		EntryHash:      &entryCopy,
	}
	return model.Create(ctx, &entry)
}

// VerifyAuditLogChain walks an organization's audit log in ID order and detects
// any modified, inserted, or deleted entries.
func VerifyAuditLogChain(ctx context.Context, orgID int64) (AuditChainReport, error) {
	logs, err := model.Query[models.AuditLog]().
		Where("organization_id", "=", orgID).
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return AuditChainReport{}, err
	}

	expectedPrev := auditGenesisHash
	for _, entry := range logs {
		// Legacy entries created before hash chaining are skipped cleanly.
		if entry.EntryHash == nil || *entry.EntryHash == "" {
			continue
		}
		if entry.PrevHash == nil || *entry.PrevHash != expectedPrev {
			return AuditChainReport{Valid: false, Checked: len(logs), BrokenLogID: entry.ID}, nil
		}
		computed := ComputeAuditEntryHash(expectedPrev, entry.OrganizationID, entry.UserID, entry.Action, entry.ResourceType, entry.ResourceID, entry.Metadata, entry.IPAddress)
		if computed != *entry.EntryHash {
			return AuditChainReport{Valid: false, Checked: len(logs), BrokenLogID: entry.ID}, nil
		}
		expectedPrev = computed
	}
	return AuditChainReport{Valid: true, Checked: len(logs)}, nil
}

func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
