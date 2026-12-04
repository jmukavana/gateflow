package ratelimit

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"go.laravel.com/model"

	"app/models"
	"app/services/gateway"
)

// acquireConcurrencyScript implements a distributed TTL-leased semaphore using a Redis ZSET.
// Crashed gateway replicas automatically lose expired leases, preventing slot leaks.
// KEYS[1] = concurrency zset key
// ARGV[1] = max_concurrency, ARGV[2] = lease_ms, ARGV[3] = member (request_id)
// Returns {allowed (1/0), active_count}
var acquireConcurrencyScript = redis.NewScript(`
local now = redis.call("TIME")
local now_ms = tonumber(now[1]) * 1000 + math.floor(tonumber(now[2]) / 1000)

local max_conc = tonumber(ARGV[1])
local lease_ms = tonumber(ARGV[2])
local member = ARGV[3]

redis.call("ZREMRANGEBYSCORE", KEYS[1], "-inf", now_ms)
local active = redis.call("ZCARD", KEYS[1])
if active >= max_conc then
  return {0, active}
end

redis.call("ZADD", KEYS[1], now_ms + lease_ms, member)
redis.call("PEXPIRE", KEYS[1], lease_ms + 5000)
return {1, active + 1}
`)

type RedisConcurrencyLimiter struct {
	Client   *redis.Client
	FailOpen bool
	LeaseTTL time.Duration
	Config   *gateway.ConfigCache
}

func NewRedisConcurrencyLimiter(client *redis.Client, failOpen bool, cfg *gateway.ConfigCache) *RedisConcurrencyLimiter {
	return &RedisConcurrencyLimiter{
		Client:   client,
		FailOpen: failOpen,
		LeaseTTL: 30 * time.Second,
		Config:   cfg,
	}
}

func (c *RedisConcurrencyLimiter) Acquire(ctx context.Context, key *models.APIKey, project *models.Project, requestID string) (func(), bool, int, error) {
	maxConc := c.resolveMaxConcurrency(ctx, key)
	if maxConc <= 0 {
		return nil, true, 0, nil
	}
	if c.Client == nil {
		if c.FailOpen {
			return nil, true, maxConc, nil
		}
		return nil, false, maxConc, fmt.Errorf("redis client not configured")
	}

	lease := c.LeaseTTL
	if project != nil && project.TimeoutMS > 0 {
		projLease := time.Duration(project.TimeoutMS)*time.Millisecond + 10*time.Second
		if projLease > lease {
			lease = projLease
		}
	}

	redisKey := fmt.Sprintf("gf:conc:key:%d", key.ID)
	res, err := acquireConcurrencyScript.Run(ctx, c.Client, []string{redisKey}, maxConc, lease.Milliseconds(), requestID).Int64Slice()
	if err != nil {
		if c.FailOpen {
			return nil, true, maxConc, nil
		}
		return nil, false, maxConc, err
	}
	if len(res) < 2 || res[0] == 0 {
		return nil, false, maxConc, nil
	}

	release := func() {
		relCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = c.Client.ZRem(relCtx, redisKey, requestID).Err()
	}
	return release, true, maxConc, nil
}

func (c *RedisConcurrencyLimiter) resolveMaxConcurrency(ctx context.Context, key *models.APIKey) int {
	if key == nil || key.PlanID == nil {
		return 0
	}
	if c.Config != nil {
		if plan, err := c.Config.GetPlan(ctx, *key.PlanID); err == nil && plan != nil && plan.MaxConcurrency > 0 {
			return plan.MaxConcurrency
		}
	}
	if plan, err := model.Find[models.Plan](ctx, *key.PlanID); err == nil && plan.MaxConcurrency > 0 {
		return plan.MaxConcurrency
	}
	return 0
}
