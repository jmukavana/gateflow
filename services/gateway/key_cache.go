package gateway

import (
	"context"
	"encoding/json"
	"time"

	"github.com/redis/go-redis/v9"

	"app/actions"
	"app/models"
)

type CachedCredential struct {
	Key        models.APIKey `json:"key"`
	SecretHash string        `json:"secret_hash"`
	Scopes     []string      `json:"scopes"`
}

type KeyCache struct {
	Client *redis.Client
	TTL    time.Duration
}

func NewKeyCache(client *redis.Client, ttl time.Duration) *KeyCache {
	if ttl <= 0 {
		ttl = 60 * time.Second
	}
	return &KeyCache{Client: client, TTL: ttl}
}

func (c *KeyCache) Verify(ctx context.Context, rawKey, pepper string, legacyPeppers ...string) (*models.APIKey, []string, error) {
	prefix, secret, ok := actions.ParseAPIKey(rawKey)
	if !ok {
		return nil, nil, actions.ErrInvalidAPIKey
	}

	cacheKey := "gf:keymeta:" + prefix
	if c != nil && c.Client != nil {
		if raw, err := c.Client.Get(ctx, cacheKey).Bytes(); err == nil {
			var cached CachedCredential
			if json.Unmarshal(raw, &cached) == nil && cached.SecretHash != "" {
				cached.Key.SecretHash = cached.SecretHash
				if !actions.VerifySecretHashWithPeppers(secret, cached.SecretHash, pepper, legacyPeppers) {
					return nil, nil, actions.ErrInvalidAPIKey
				}
				if cached.Key.RevokedAt != nil {
					return nil, nil, actions.ErrRevokedAPIKey
				}
				if cached.Key.ExpiresAt != nil && time.Now().UTC().After(*cached.Key.ExpiresAt) {
					return nil, nil, actions.ErrExpiredAPIKey
				}
				return &cached.Key, cached.Scopes, nil
			}
		}
	}

	key, scopes, err := actions.VerifyAPIKey(ctx, rawKey, pepper, legacyPeppers...)
	if err != nil {
		return nil, nil, err
	}

	if c != nil && c.Client != nil {
		if b, err := json.Marshal(CachedCredential{Key: *key, SecretHash: key.SecretHash, Scopes: scopes}); err == nil {
			_ = c.Client.Set(ctx, cacheKey, b, c.TTL).Err()
		}
	}
	return key, scopes, nil
}

func (c *KeyCache) Invalidate(ctx context.Context, prefix string) {
	if c == nil || c.Client == nil || prefix == "" {
		return
	}
	_ = c.Client.Del(ctx, "gf:keymeta:"+prefix).Err()
}
