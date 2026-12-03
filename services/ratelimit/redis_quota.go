package ratelimit

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// reserveQuotaScript atomically checks and increments a monthly quota counter.
// KEYS[1] = quota key, ARGV[1] = quota_limit, ARGV[2] = allow_overage (0 or 1), ARGV[3] = ttl_seconds
// Returns {allowed (1/0), remaining}
var reserveQuotaScript = redis.NewScript(`
local limit = tonumber(ARGV[1])
local allow_overage = tonumber(ARGV[2])
local ttl = tonumber(ARGV[3])

local current = tonumber(redis.call("GET", KEYS[1]) or "0")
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

type RedisQuotaManager struct {
	Client   *redis.Client
	FailOpen bool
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
	limit := q.resolveMonthlyLimit(ctx, key)

	mq, err := model.Query[models.MonthlyQuota]().
		Where("api_key_id", "=", key.ID).
		Where("billing_period", "=", period).
		First(ctx)
	if err != nil {
		var notFound *db.NotFoundError
		if !errors.As(err, &notFound) {
			return 0, false, err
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
			// Handle concurrent creation race cleanly
			mq, err = model.Query[models.MonthlyQuota]().
				Where("api_key_id", "=", key.ID).
				Where("billing_period", "=", period).
				First(ctx)
			if err != nil {
				return 0, false, err
			}
		}
	}

	redisKey := fmt.Sprintf("gf:quota:%d:%s", key.ID, period)
	// Seed Redis if missing from DB state (e.g., after Redis restart)
	q.Client.SetNX(ctx, redisKey, mq.UsedCount, 40*24*3600*1e9)

	allowOverage := 0
	if mq.OveragePolicy == "allow" {
		allowOverage = 1
	}

	res, err := reserveQuotaScript.Run(ctx, q.Client, []string{redisKey}, mq.QuotaLimit, allowOverage, 40*24*3600).Int64Slice()
	if err != nil {
		if q.FailOpen {
			return mq.QuotaLimit, true, nil
		}
		return 0, false, err
	}
	if len(res) < 2 {
		return 0, false, fmt.Errorf("unexpected quota script response")
	}
	return res[1], res[0] == 1, nil
}

func (q *RedisQuotaManager) resolveMonthlyLimit(ctx context.Context, key *models.APIKey) int64 {
	if key.MonthlyQuota != nil && *key.MonthlyQuota > 0 {
		return *key.MonthlyQuota
	}
	if key.PlanID != nil {
		if plan, err := model.Find[models.Plan](ctx, *key.PlanID); err == nil && plan.MonthlyQuota > 0 {
			return plan.MonthlyQuota
		}
	}
	return 10000
}
