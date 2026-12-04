package actions

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.laravel.com/config"
	"go.laravel.com/model"

	"app/models"
	appcrypto "app/support/crypto"
)

func webhookEncryptionKey(ctx context.Context) string {
	if cfg := config.From(ctx); cfg != nil && cfg.App.Key != "" {
		return cfg.App.Key
	}
	return ""
}

func EncryptWebhookSecret(ctx context.Context, rawSecret string) (string, error) {
	key := webhookEncryptionKey(ctx)
	if key == "" {
		return rawSecret, nil
	}
	return appcrypto.Encrypt(rawSecret, key)
}

func DecryptWebhookSecret(ctx context.Context, stored string) (string, error) {
	return appcrypto.Decrypt(stored, webhookEncryptionKey(ctx))
}

func GenerateWebhookSecret() (rawSecret, prefix string, err error) {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		return "", "", err
	}
	rawSecret = "whsec_" + hex.EncodeToString(b)
	prefix = rawSecret[:14]
	return rawSecret, prefix, nil
}

func SignWebhookPayload(secret string, timestamp int64, payload []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(strconv.FormatInt(timestamp, 10)))
	mac.Write([]byte("."))
	mac.Write(payload)
	return fmt.Sprintf("t=%d,v1=%s", timestamp, hex.EncodeToString(mac.Sum(nil)))
}

func VerifyWebhookSignature(secret, header string, payload []byte, now time.Time, tolerance time.Duration) bool {
	var ts int64
	var sig string
	for _, part := range strings.Split(header, ",") {
		kv := strings.SplitN(strings.TrimSpace(part), "=", 2)
		if len(kv) != 2 {
			continue
		}
		switch kv[0] {
		case "t":
			ts, _ = strconv.ParseInt(kv[1], 10, 64)
		case "v1":
			sig = kv[1]
		}
	}
	if ts == 0 || sig == "" {
		return false
	}
	diff := now.Unix() - ts
	if diff < 0 {
		diff = -diff
	}
	if time.Duration(diff)*time.Second > tolerance {
		return false
	}

	expected := SignWebhookPayload(secret, ts, payload)
	return hmac.Equal([]byte(expected), []byte(fmt.Sprintf("t=%d,v1=%s", ts, sig)))
}

func CreateWebhookEndpoint(ctx context.Context, orgID int64, projectID *int64, url string, description *string, events []string, actorUserID int64, ip string) (models.WebhookEndpoint, string, error) {
	rawSecret, prefix, err := GenerateWebhookSecret()
	if err != nil {
		return models.WebhookEndpoint{}, "", err
	}

	var eventsJSON *string
	if len(events) > 0 {
		raw, _ := json.Marshal(events)
		s := string(raw)
		eventsJSON = &s
	}

	encryptedSecret, err := EncryptWebhookSecret(ctx, rawSecret)
	if err != nil {
		return models.WebhookEndpoint{}, "", err
	}

	ep := models.WebhookEndpoint{
		UUID:            uuid.New(),
		OrganizationID:  orgID,
		ProjectID:       projectID,
		URL:             url,
		Description:     description,
		SecretEncrypted: encryptedSecret,
		SecretPrefix:    prefix,
		Events:          eventsJSON,
		IsEnabled:       true,
	}
	if err := model.Create(ctx, &ep); err != nil {
		return models.WebhookEndpoint{}, "", err
	}
	_ = RecordAuditLog(ctx, &orgID, &actorUserID, "webhook.created", "webhook_endpoint", ep.UUID.String(), map[string]any{"url": url}, ip)
	return ep, rawSecret, nil
}

func RotateWebhookSecret(ctx context.Context, ep *models.WebhookEndpoint, actorUserID int64, ip string) (string, error) {
	rawSecret, prefix, err := GenerateWebhookSecret()
	if err != nil {
		return "", err
	}
	encryptedSecret, err := EncryptWebhookSecret(ctx, rawSecret)
	if err != nil {
		return "", err
	}
	ep.SecretEncrypted = encryptedSecret
	ep.SecretPrefix = prefix
	if err := model.Save(ctx, ep); err != nil {
		return "", err
	}
	_ = RecordAuditLog(ctx, &ep.OrganizationID, &actorUserID, "webhook.secret_rotated", "webhook_endpoint", ep.UUID.String(), nil, ip)
	return rawSecret, nil
}
