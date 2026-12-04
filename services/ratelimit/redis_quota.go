package ratelimit

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services/gateway"
)

// seedAndReserveQuotaScript atomically seeds the monthly quota counter if absent
// and reserves 1 unit in a SINGLE Redis RTT.
// KEYS[1] = quota key
// ARGV[1] = seed_value, ARGV[2] = quota_limit, ARGV[3] = allow_overage (0/1), ARGV[4] = ttl_seconds
// Returns {allowed (1/0), remaining}
var seedAndReserveQuotaScript = redis.NewScript(`
local seed = tonumber(ARGV[1])
local limit = tonumber(ARGV[2])
local allow_overage = tonumber(ARGV[3])
local ttl = tonumber(ARGV[4])

local current = redis.call("GET", KEYS[1])
if not current then
  redis.call("SET", KEYS[1], seed, "EX", ttl)
  current = seed
else
  current = tonumber(current)
end

if allow_overage == 0 and current >= limit then
  return {0, 0}
end

local next_val = redis.call("INCR", KEYS[1])
if next_val == 1 then
  redis.call("EXPIRE", KEYS[1], ttl)
end
local rem = limit - next_val
if rem < 0 then rem = 0 end
return {1, rem}
`)

// releaseQuotaScript atomically refunds 1 quota unit (clamped at 0) when a
// gateway-internal failure occurs before upstream execution.
var releaseQuotaScript = redis.NewScript(`
local current = tonumber(redis.call("GET", KEYS[1]) or "0")
if current <= 0 then
  return 0
end
return redis.call("DECR", KEYS[1])
`)

type quotaMeta struct {
	limit        int64
	usedSeed     int64
	allowOverage int
	expiresAt    time.Time
}

type RedisQuotaManager struct {
	Client   *redis.Client
	FailOpen bool
	Config   *gateway.ConfigCache

	metaL1 sync.Map // key: "<apiKeyID>:<period>" -> quotaMeta
}

func NewRedisQuotaManager(client *redis.Client, failOpen bool) *RedisQuotaManager {
	return &RedisQuotaManager{
		Client:   client,
		FailOpen: failOpen,
	}
}

func (q *RedisQuotaManager) Reserve(ctx context.Context, key *models.APIKey, project *models.Project) (int64, bool, error) {
	if q.Client == nil {
		if q.FailOpen {
			return 0, true, nil
		}
		return 0, false, fmt.Errorf("redis client not configured")
	}

	now := date.Now(ctx).UTC()
	period := now.Format("2006-01")

	meta, err := q.loadQuotaMeta(ctx, key, period)
	if err != nil {
		if q.FailOpen {
			return 0, true, nil
		}
		return 0, false, err
	}

	redisKey := fmt.Sprintf("gf:quota:%d:%s", key.ID, period)
	res, err := seedAndReserveQuotaScript.Run(ctx, q.Client, []string{redisKey}, meta.usedSeed, meta.limit, meta.allowOverage, 40*24*3600).Int64Slice()
	if err != nil {
		if q.FailOpen {
			return meta.limit, true, nil
		}
		return 0, false, err
	}
	if len(res) < 2 {
		return 0, false, fmt.Errorf("unexpected quota script response")
	}
	return res[1], res[0] == 1, nil
}

// Release refunds a previously reserved quota unit if the request aborted before reaching upstream.
func (q *RedisQuotaManager) Release(ctx context.Context, key *models.APIKey, project *models.Project) {
	if q.Client == nil || key == nil {
		return
	}
	period := date.Now(ctx).UTC().Format("2006-01")
	redisKey := fmt.Sprintf("gf:quota:%d:%s", key.ID, period)
	_ = releaseQuotaScript.Run(ctx, q.Client, []string{redisKey}).Err()
}

func (q *RedisQuotaManager) InvalidateKey(apiKeyID int64) {
	prefix := fmt.Sprintf("%d:", apiKeyID)
	q.metaL1.Range(func(k, _ any) bool {
		if ks, ok := k.(string); ok && len(ks) >= len(prefix) && ks[:len(prefix)] == prefix {
			q.metaL1.Delete(k)
		}
		return true
	})
}

func (q *RedisQuotaManager) loadQuotaMeta(ctx context.Context, key *models.APIKey, period string) (quotaMeta, error) {
	cacheKey := fmt.Sprintf("%d:%s", key.ID, period)
	if raw, ok := q.metaL1.Load(cacheKey); ok {
		m := raw.(quotaMeta)
		if time.Now().Before(m.expiresAt) {
			return m, nil
		}
		q.metaL1.Delete(cacheKey)
	}

	limit := q.resolveMonthlyLimit(ctx, key)
	mq, err := model.Query[models.MonthlyQuota]().
		Where("api_key_id", "=", key.ID).
		Where("billing_period", "=", period).
		First(ctx)
	if err != nil {
		var notFound *db.NotFoundError
		if !errors.As(err, &notFound) {
			return quotaMeta{}, err
		}
		mq = models.MonthlyQuota{
			UUID:           uuid.New(),
			OrganizationID: key.OrganizationID,
			APIKeyID:       key.ID,
			BillingPeriod:  period,
			QuotaLimit:     limit,
			UsedCount:      0,
			OveragePolicy:  "block",
		}
		if err := model.Create(ctx, &mq); err != nil {
			mq, err = model.Query[models.MonthlyQuota]().
				Where("api_key_id", "=", key.ID).
				Where("billing_period", "=", period).
				First(ctx)
			if err != nil {
				return quotaMeta{}, err
			}
		}
	}

	allowOverage := 0
	if mq.OveragePolicy == "allow" {
		allowOverage = 1
	}

	m := quotaMeta{
		limit:        mq.QuotaLimit,
		usedSeed:     mq.UsedCount,
		allowOverage: allowOverage,
		expiresAt:    time.Now().Add(30 * time.Second),
	}
	q.metaL1.Store(cacheKey, m)
	return m, nil
}

func (q *RedisQuotaManager) resolveMonthlyLimit(ctx context.Context, key *models.APIKey) int64 {
	if key.MonthlyQuota != nil && *key.MonthlyQuota > 0 {
		return *key.MonthlyQuota
	}
	if key.PlanID != nil {
		if q.Config != nil {
			if plan, err := q.Config.GetPlan(ctx, *key.PlanID); err == nil && plan != nil && plan.MonthlyQuota > 0 {
				return plan.MonthlyQuota
			}
		}
		if plan, err := model.Find[models.Plan](ctx, *key.PlanID); err == nil && plan.MonthlyQuota > 0 {
			return plan.MonthlyQuota
		}
	}
	return 10000
}
