package actions

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

var (
	ErrInvalidOrgToken = errors.New("invalid management token")
	ErrRevokedOrgToken = errors.New("management token revoked")
	ErrExpiredOrgToken = errors.New("management token expired")
)

func ParseOrganizationToken(raw string) (prefix, secret string, ok bool) {
	parts := strings.Split(strings.TrimSpace(raw), "_")
	// Expected format: gfm_<12hex>_<48hex>
	if len(parts) != 3 || parts[0] != "gfm" || len(parts[1]) == 0 || len(parts[2]) < 16 {
		return "", "", false
	}
	return parts[0] + "_" + parts[1], parts[2], true
}

func CreateOrganizationToken(ctx context.Context, orgID, actorUserID int64, name string, scopes []string, expiresAt *time.Time, ip, pepper string) (models.OrganizationToken, string, error) {
	prefixBytes := make([]byte, 6)
	if _, err := rand.Read(prefixBytes); err != nil {
		return models.OrganizationToken{}, "", err
	}
	secretBytes := make([]byte, 24)
	if _, err := rand.Read(secretBytes); err != nil {
		return models.OrganizationToken{}, "", err
	}

	prefix := "gfm_" + hex.EncodeToString(prefixBytes)
	secret := hex.EncodeToString(secretBytes)
	fullToken := prefix + "_" + secret

	var scopesJSON *string
	normScopes := normalizeScopes(scopes)
	if len(normScopes) == 0 {
		normScopes = []string{"*"}
	}
	if b, err := json.Marshal(normScopes); err == nil {
		s := string(b)
		scopesJSON = &s
	}

	tok := models.OrganizationToken{
		UUID:            uuid.New(),
		OrganizationID:  orgID,
		CreatedByUserID: actorUserID,
		Name:            strings.TrimSpace(name),
		Prefix:          prefix,
		TokenHash:       HashAPIKeySecret(secret, pepper),
		Scopes:          scopesJSON,
		ExpiresAt:       expiresAt,
	}
	if err := model.Create(ctx, &tok); err != nil {
		return models.OrganizationToken{}, "", fmt.Errorf("create organization token: %w", err)
	}
	_ = RecordAuditLog(ctx, &orgID, &actorUserID, "org_token.created", "organization_token", tok.UUID.String(), map[string]any{"name": tok.Name, "prefix": tok.Prefix}, ip)
	return tok, fullToken, nil
}

func VerifyOrganizationToken(ctx context.Context, rawToken, pepper string, legacyPeppers ...string) (*models.OrganizationToken, []string, error) {
	prefix, secret, ok := ParseOrganizationToken(rawToken)
	if !ok {
		return nil, nil, ErrInvalidOrgToken
	}

	tok, err := model.Query[models.OrganizationToken]().
		Where("prefix", "=", prefix).
		First(ctx)
	if err != nil {
		var notFound *db.NotFoundError
		if errors.As(err, &notFound) {
			return nil, nil, ErrInvalidOrgToken
		}
		return nil, nil, err
	}

	if !VerifySecretHashWithPeppers(secret, tok.TokenHash, pepper, legacyPeppers) {
		return nil, nil, ErrInvalidOrgToken
	}
	if tok.RevokedAt != nil {
		return nil, nil, ErrRevokedOrgToken
	}
	if tok.ExpiresAt != nil && date.Now(ctx).After(*tok.ExpiresAt) {
		return nil, nil, ErrExpiredOrgToken
	}

	var scopes []string
	if tok.Scopes != nil && *tok.Scopes != "" {
		_ = json.Unmarshal([]byte(*tok.Scopes), &scopes)
	}
	return &tok, scopes, nil
}

func RevokeOrganizationToken(ctx context.Context, tok *models.OrganizationToken, actorUserID int64, ip string) error {
	now := date.Now(ctx)
	tok.RevokedAt = &now
	if err := model.Save(ctx, tok); err != nil {
		return err
	}
	return RecordAuditLog(ctx, &tok.OrganizationID, &actorUserID, "org_token.revoked", "organization_token", tok.UUID.String(), map[string]any{"prefix": tok.Prefix}, ip)
}
