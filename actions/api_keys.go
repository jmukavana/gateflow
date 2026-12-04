package actions

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"

	"app/mails"
	"app/models"
)

type GeneratedKey struct {
	FullKey    string
	Prefix     string
	SecretHash string
}

type CreateAPIKeyParams struct {
	OrganizationID int64
	ProjectID      int64
	ClientID       *int64
	PlanID         *int64
	Name           string
	Environment    string
	MonthlyQuota   *int64
	RateLimitRPM   *int
	ExpiresAt      *time.Time
	Scopes         []string
	AllowedCIDRs   []string
	RotatedFromID  *int64
	ActorUserID    int64
	IPAddress      string
}

func GenerateAPIKey(environment, pepper string) (GeneratedKey, error) {
	if environment != "test" {
		environment = "live"
	}

	prefixBytes := make([]byte, 6)
	if _, err := rand.Read(prefixBytes); err != nil {
		return GeneratedKey{}, fmt.Errorf("generate key prefix: %w", err)
	}
	secretBytes := make([]byte, 24)
	if _, err := rand.Read(secretBytes); err != nil {
		return GeneratedKey{}, fmt.Errorf("generate key secret: %w", err)
	}

	prefix := fmt.Sprintf("gf_%s_%s", environment, hex.EncodeToString(prefixBytes))
	secret := hex.EncodeToString(secretBytes)
	fullKey := prefix + "_" + secret

	return GeneratedKey{
		FullKey:    fullKey,
		Prefix:     prefix,
		SecretHash: HashAPIKeySecret(secret, pepper),
	}, nil
}

func HashAPIKeySecret(secret, pepper string) string {
	mac := hmac.New(sha256.New, []byte(pepper))
	mac.Write([]byte(secret))
	return hex.EncodeToString(mac.Sum(nil))
}

func ParseAPIKey(rawKey string) (prefix string, secret string, ok bool) {
	parts := strings.Split(strings.TrimSpace(rawKey), "_")
	// Expected format: gf_<live|test>_<12hex>_<48hex>
	if len(parts) != 4 || parts[0] != "gf" || (parts[1] != "live" && parts[1] != "test") {
		return "", "", false
	}
	if len(parts[2]) == 0 || len(parts[3]) < 16 {
		return "", "", false
	}
	return strings.Join(parts[:3], "_"), parts[3], true
}

func VerifySecretHash(secret, expectedHash, pepper string) bool {
	computed := HashAPIKeySecret(secret, pepper)
	return subtle.ConstantTimeCompare([]byte(computed), []byte(expectedHash)) == 1
}

// VerifySecretHashWithPeppers verifies a secret against the active pepper first, then
// falls back to any legacy peppers to support zero-downtime key-pepper rotation.
func VerifySecretHashWithPeppers(secret, expectedHash, primaryPepper string, legacyPeppers []string) bool {
	if VerifySecretHash(secret, expectedHash, primaryPepper) {
		return true
	}
	for _, legacy := range legacyPeppers {
		if legacy == "" {
			continue
		}
		if VerifySecretHash(secret, expectedHash, legacy) {
			return true
		}
	}
	return false
}

// NormalizeCIDRs validates and normalizes IP addresses or CIDR ranges (e.g., "203.0.113.5" -> "203.0.113.5/32").
func NormalizeCIDRs(entries []string) ([]string, error) {
	seen := make(map[string]struct{}, len(entries))
	out := make([]string, 0, len(entries))
	for _, raw := range entries {
		s := strings.TrimSpace(raw)
		if s == "" {
			continue
		}
		var prefix netip.Prefix
		if strings.Contains(s, "/") {
			p, err := netip.ParsePrefix(s)
			if err != nil {
				return nil, fmt.Errorf("invalid CIDR %q: %w", s, err)
			}
			prefix = p.Masked()
		} else {
			addr, err := netip.ParseAddr(s)
			if err != nil {
				return nil, fmt.Errorf("invalid IP address %q: %w", s, err)
			}
			addr = addr.Unmap()
			prefix = netip.PrefixFrom(addr, addr.BitLen())
		}
		norm := prefix.String()
		if _, ok := seen[norm]; !ok {
			seen[norm] = struct{}{}
			out = append(out, norm)
		}
	}
	return out, nil
}

// IsIPAllowed checks whether clientIP matches at least one CIDR in allowedCIDRsJSON.
// An empty or nil allowlist permits all client IPs.
func IsIPAllowed(allowedCIDRsJSON *string, clientIP string) bool {
	if allowedCIDRsJSON == nil || strings.TrimSpace(*allowedCIDRsJSON) == "" {
		return true
	}
	var cidrs []string
	if err := json.Unmarshal([]byte(*allowedCIDRsJSON), &cidrs); err != nil || len(cidrs) == 0 {
		return true
	}

	host := strings.TrimSpace(clientIP)
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	addr, err := netip.ParseAddr(host)
	if err != nil {
		return false
	}
	addr = addr.Unmap()

	for _, c := range cidrs {
		if p, err := netip.ParsePrefix(c); err == nil && p.Contains(addr) {
			return true
		}
		if a, err := netip.ParseAddr(c); err == nil && a.Unmap() == addr {
			return true
		}
	}
	return false
}

func HasRequiredScopes(granted []string, required []string) bool {
	if len(required) == 0 {
		return true
	}
	for _, req := range required {
		if !scopeMatchesAny(req, granted) {
			return false
		}
	}
	return true
}

func scopeMatchesAny(required string, granted []string) bool {
	for _, g := range granted {
		if g == "*" || g == required {
			return true
		}
		if strings.HasSuffix(g, ":*") {
			ns := strings.TrimSuffix(g, "*")
			if strings.HasPrefix(required, ns) {
				return true
			}
		}
	}
	return false
}

func CreateAPIKey(ctx context.Context, params CreateAPIKeyParams, pepper string) (models.APIKey, string, error) {
	gen, err := GenerateAPIKey(params.Environment, pepper)
	if err != nil {
		return models.APIKey{}, "", err
	}

	var created models.APIKey
	err = db.Transaction(ctx, func(ctx context.Context) error {
		env := params.Environment
		if env != "test" {
			env = "live"
		}
		var allowedCIDRsJSON *string
		if len(params.AllowedCIDRs) > 0 {
			normCIDRs, err := NormalizeCIDRs(params.AllowedCIDRs)
			if err != nil {
				return err
			}
			if len(normCIDRs) > 0 {
				raw, _ := json.Marshal(normCIDRs)
				s := string(raw)
				allowedCIDRsJSON = &s
			}
		}

		created = models.APIKey{
			UUID:           uuid.New(),
			OrganizationID: params.OrganizationID,
			ProjectID:      params.ProjectID,
			ClientID:       params.ClientID,
			PlanID:         params.PlanID,
			Name:           params.Name,
			Environment:    env,
			Prefix:         gen.Prefix,
			SecretHash:     gen.SecretHash,
			AllowedCIDRs:   allowedCIDRsJSON,
			PepperVersion:  1,
			MonthlyQuota:   params.MonthlyQuota,
			RateLimitRPM:   params.RateLimitRPM,
			ExpiresAt:      params.ExpiresAt,
			RotatedFromID:  params.RotatedFromID,
		}
		if err := model.Create(ctx, &created); err != nil {
			return fmt.Errorf("create api key: %w", err)
		}

		for _, s := range normalizeScopes(params.Scopes) {
			scopeRow := models.APIKeyScope{
				APIKeyID: created.ID,
				Scope:    s,
			}
			if err := model.Create(ctx, &scopeRow); err != nil {
				return fmt.Errorf("create api key scope: %w", err)
			}
		}

		return RecordAuditLog(ctx, &params.OrganizationID, &params.ActorUserID, "api_key.created", "api_key", created.UUID.String(), map[string]any{"name": created.Name, "prefix": created.Prefix}, params.IPAddress)
	})
	if err == nil {
		notifyKeyEvent(ctx, created.OrganizationID, created.ProjectID, &created, "api_key.created")
	}
	return created, gen.FullKey, err
}

func RotateAPIKey(ctx context.Context, existing *models.APIKey, revokeOld bool, actorUserID int64, ip, pepper string) (models.APIKey, string, error) {
	scopes, err := model.Query[models.APIKeyScope]().
		Where("api_key_id", "=", existing.ID).
		Get(ctx)
	if err != nil {
		return models.APIKey{}, "", err
	}
	scopeNames := make([]string, 0, len(scopes))
	for _, s := range scopes {
		scopeNames = append(scopeNames, s.Scope)
	}

	var existingCIDRs []string
	if existing.AllowedCIDRs != nil && *existing.AllowedCIDRs != "" {
		_ = json.Unmarshal([]byte(*existing.AllowedCIDRs), &existingCIDRs)
	}

	var rotated models.APIKey
	var fullKey string
	err = db.Transaction(ctx, func(ctx context.Context) error {
		rotated, fullKey, err = CreateAPIKey(ctx, CreateAPIKeyParams{
			OrganizationID: existing.OrganizationID,
			ProjectID:      existing.ProjectID,
			ClientID:       existing.ClientID,
			PlanID:         existing.PlanID,
			Name:           existing.Name + " (rotated)",
			Environment:    existing.Environment,
			MonthlyQuota:   existing.MonthlyQuota,
			RateLimitRPM:   existing.RateLimitRPM,
			ExpiresAt:      existing.ExpiresAt,
			Scopes:         scopeNames,
			AllowedCIDRs:   existingCIDRs,
			RotatedFromID:  &existing.ID,
			ActorUserID:    actorUserID,
			IPAddress:      ip,
		}, pepper)
		if err != nil {
			return err
		}

		if revokeOld {
			now := date.Now(ctx)
			existing.RevokedAt = &now
			if err := model.Save(ctx, existing); err != nil {
				return err
			}
		}
		return nil
	})
	return rotated, fullKey, err
}

func RevokeAPIKey(ctx context.Context, key *models.APIKey, actorUserID int64, ip string) error {
	now := date.Now(ctx)
	key.RevokedAt = &now
	if err := model.Save(ctx, key); err != nil {
		return err
	}
	if err := RecordAuditLog(ctx, &key.OrganizationID, &actorUserID, "api_key.revoked", "api_key", key.UUID.String(), map[string]any{"prefix": key.Prefix}, ip); err != nil {
		return err
	}
	notifyKeyEvent(ctx, key.OrganizationID, key.ProjectID, key, "api_key.revoked")
	return nil
}

func notifyKeyEvent(ctx context.Context, orgID, projectID int64, key *models.APIKey, eventType string) {
	org, err := model.Find[models.Organization](ctx, orgID)
	if err != nil || org.BillingEmail == nil || *org.BillingEmail == "" {
		return
	}
	projName := ""
	if proj, err := model.Find[models.Project](ctx, projectID); err == nil {
		projName = proj.Name
	}

	var m mail.Mailable
	if eventType == "api_key.created" {
		m = mails.APIKeyCreated{
			OrganizationName: org.Name,
			ProjectName:      projName,
			KeyName:          key.Name,
			KeyPrefix:        key.Prefix,
			Environment:      key.Environment,
		}
	} else {
		m = mails.APIKeyRevoked{
			OrganizationName: org.Name,
			ProjectName:      projName,
			KeyName:          key.Name,
			KeyPrefix:        key.Prefix,
		}
	}

	_ = mail.To(mail.Addr(*org.BillingEmail)).Send(ctx, m)
	_ = model.Create(ctx, &models.NotificationLog{
		UUID:           uuid.New(),
		OrganizationID: org.ID,
		APIKeyID:       &key.ID,
		Channel:        "email",
		EventType:      eventType,
		Recipient:      *org.BillingEmail,
		Status:         "sent",
	})
}

func VerifyAPIKey(ctx context.Context, rawKey, pepper string, legacyPeppers ...string) (*models.APIKey, []string, error) {
	prefix, secret, ok := ParseAPIKey(rawKey)
	if !ok {
		return nil, nil, ErrInvalidAPIKey
	}

	key, err := model.Query[models.APIKey]().
		Where("prefix", "=", prefix).
		First(ctx)
	if err != nil {
		var notFound *db.NotFoundError
		if errors.As(err, &notFound) {
			return nil, nil, ErrInvalidAPIKey
		}
		return nil, nil, err
	}

	if !VerifySecretHashWithPeppers(secret, key.SecretHash, pepper, legacyPeppers) {
		return nil, nil, ErrInvalidAPIKey
	}
	if key.RevokedAt != nil {
		return nil, nil, ErrRevokedAPIKey
	}
	if key.ExpiresAt != nil && date.Now(ctx).After(*key.ExpiresAt) {
		return nil, nil, ErrExpiredAPIKey
	}

	scopeRows, err := model.Query[models.APIKeyScope]().
		Where("api_key_id", "=", key.ID).
		Get(ctx)
	if err != nil {
		return nil, nil, err
	}
	scopes := make([]string, 0, len(scopeRows))
	for _, row := range scopeRows {
		scopes = append(scopes, row.Scope)
	}
	return &key, scopes, nil
}

var (
	ErrInvalidAPIKey = errors.New("invalid api key")
	ErrRevokedAPIKey = errors.New("api key has been revoked")
	ErrExpiredAPIKey = errors.New("api key has expired")
)

func normalizeScopes(scopes []string) []string {
	seen := make(map[string]struct{}, len(scopes))
	out := make([]string, 0, len(scopes))
	for _, s := range scopes {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	return out
}
