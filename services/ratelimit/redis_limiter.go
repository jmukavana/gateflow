package ratelimit

import (
	"context"
	"fmt"
	"sort"

	"github.com/redis/go-redis/v9"
	"go.laravel.com/model"

	"app/models"
	"app/services/gateway"
)

// fixedWindowScript atomically increments a fixed window counter using Redis TIME.
// KEYS[1] = key, ARGV[1] = max_requests, ARGV[2] = window_seconds
// Returns {allowed (1/0), remaining, reset_unix, retry_after_sec}
var fixedWindowScript = redis.NewScript(`
local now = redis.call("TIME")
local now_sec = tonumber(now[1])
local limit = tonumber(ARGV[1])
local window = tonumber(ARGV[2])
local bucket = math.floor(now_sec / window)
local reset = (bucket + 1) * window
local key = KEYS[1] .. ":" .. bucket

local current = tonumber(redis.call("GET", key) or "0")
if current >= limit then
  local retry = reset - now_sec
  if retry < 1 then retry = 1 end
  return {0, 0, reset, retry}
end

local next_val = redis.call("INCR", key)
if next_val == 1 then
  redis.call("EXPIRE", key, window + 5)
end
local rem = limit - next_val
if rem < 0 then rem = 0 end
return {1, rem, reset, 0}
`)

// slidingWindowScript implements a weighted sliding-window counter using Redis TIME.
// KEYS[1] = key prefix, ARGV[1] = max_requests, ARGV[2] = window_seconds
var slidingWindowScript = redis.NewScript(`
local now = redis.call("TIME")
local now_sec = tonumber(now[1])
local now_us = tonumber(now[2])
local now_ms = now_sec * 1000 + math.floor(now_us / 1000)

local limit = tonumber(ARGV[1])
local window = tonumber(ARGV[2])
local window_ms = window * 1000

local curr_bucket = math.floor(now_ms / window_ms)
local prev_bucket = curr_bucket - 1
local elapsed_ms = now_ms % window_ms
local weight = (window_ms - elapsed_ms) / window_ms

local curr_key = KEYS[1] .. ":sw:" .. curr_bucket
local prev_key = KEYS[1] .. ":sw:" .. prev_bucket

local curr_cnt = tonumber(redis.call("GET", curr_key) or "0")
local prev_cnt = tonumber(redis.call("GET", prev_key) or "0")
local est = curr_cnt + (prev_cnt * weight)

local reset = math.ceil((curr_bucket + 1) * window_ms / 1000)
if est + 1 > limit then
  local retry = math.ceil((window_ms - elapsed_ms) / 1000)
  if retry < 1 then retry = 1 end
  return {0, 0, reset, retry}
end

local new_cnt = redis.call("INCR", curr_key)
if new_cnt == 1 then
  redis.call("EXPIRE", curr_key, window * 2 + 10)
end
local rem = math.floor(limit - (new_cnt + (prev_cnt * weight)))
if rem < 0 then rem = 0 end
return {1, rem, reset, 0}
`)

// tokenBucketScript implements an atomic token bucket using Redis TIME.
// KEYS[1] = bucket key, ARGV[1] = capacity, ARGV[2] = refill_per_sec, ARGV[3] = ttl_seconds
var tokenBucketScript = redis.NewScript(`
local now = redis.call("TIME")
local now_ms = tonumber(now[1]) * 1000 + math.floor(tonumber(now[2]) / 1000)

local capacity = tonumber(ARGV[1])
local refill_per_ms = tonumber(ARGV[2]) / 1000.0
local ttl = tonumber(ARGV[3])

local vals = redis.call("HMGET", KEYS[1], "tokens", "ts")
local tokens = tonumber(vals[1])
local last_ts = tonumber(vals[2])

if tokens == nil or last_ts == nil then
  tokens = capacity
  last_ts = now_ms
else
  local elapsed = math.max(0, now_ms - last_ts)
  tokens = math.min(capacity, tokens + elapsed * refill_per_ms)
  last_ts = now_ms
end

local reset = tonumber(now[1]) + math.ceil((capacity - tokens) / tonumber(ARGV[2]))
if tokens < 1.0 then
  local retry = math.ceil((1.0 - tokens) / tonumber(ARGV[2]))
  if retry < 1 then retry = 1 end
  redis.call("HMSET", KEYS[1], "tokens", tostring(tokens), "ts", tostring(last_ts))
  redis.call("EXPIRE", KEYS[1], ttl)
  return {0, 0, reset, retry}
end

tokens = tokens - 1.0
redis.call("HMSET", KEYS[1], "tokens", tostring(tokens), "ts", tostring(last_ts))
redis.call("EXPIRE", KEYS[1], ttl)
return {1, math.floor(tokens), reset, 0}
`)

type RedisLimiter struct {
	Client   *redis.Client
	FailOpen bool
}

func NewRedisLimiter(client *redis.Client, failOpen bool) *RedisLimiter {
	return &RedisLimiter{
		Client:   client,
		FailOpen: failOpen,
	}
}

func (l *RedisLimiter) Check(ctx context.Context, key *models.APIKey, project *models.Project, route *models.UpstreamRoute) (gateway.RateLimitDecision, error) {
	rules, err := model.Query[models.RateLimitRule]().
		Where("organization_id", "=", key.OrganizationID).
		Where("is_enabled", "=", true).
		Get(ctx)
	if err != nil {
		return gateway.RateLimitDecision{}, err
	}

	matching := filterMatchingRules(rules, key, project, route)
	if len(matching) == 0 {
		rpm := 60
		if key.RateLimitRPM != nil && *key.RateLimitRPM > 0 {
			rpm = *key.RateLimitRPM
		} else if key.PlanID != nil {
			if plan, err := model.Find[models.Plan](ctx, *key.PlanID); err == nil && plan.RequestsPerMinute > 0 {
				rpm = plan.RequestsPerMinute
			}
		}
		matching = append(matching, models.RateLimitRule{
			ID:            0,
			Algorithm:     models.AlgoSlidingWindow,
			MaxRequests:   rpm,
			WindowSeconds: 60,
		})
	}

	best := gateway.RateLimitDecision{Allowed: true, Limit: 1<<31 - 1, Remaining: 1<<31 - 1}
	for _, rule := range matching {
		scopeKey := fmt.Sprintf("gf:rl:org:%d:proj:%d:key:%d:rule:%d", key.OrganizationID, project.ID, key.ID, rule.ID)
		dec, err := l.EvalRule(ctx, scopeKey, rule)
		if err != nil {
			if l.FailOpen {
				return gateway.RateLimitDecision{Allowed: true, Limit: rule.MaxRequests, Remaining: rule.MaxRequests}, nil
			}
			return gateway.RateLimitDecision{}, err
		}
		if !dec.Allowed {
			return dec, nil
		}
		if dec.Remaining < best.Remaining {
			best = dec
		}
	}

	return best, nil
}

func (l *RedisLimiter) EvalRule(ctx context.Context, key string, rule models.RateLimitRule) (gateway.RateLimitDecision, error) {
	if l.Client == nil {
		return gateway.RateLimitDecision{}, fmt.Errorf("redis client not configured")
	}
	if rule.WindowSeconds <= 0 {
		rule.WindowSeconds = 60
	}

	var res []int64
	var err error

	switch rule.Algorithm {
	case models.AlgoFixedWindow:
		res, err = fixedWindowScript.Run(ctx, l.Client, []string{key}, rule.MaxRequests, rule.WindowSeconds).Int64Slice()
	case models.AlgoTokenBucket:
		capacity := rule.MaxRequests
		if rule.BurstCapacity != nil && *rule.BurstCapacity > 0 {
			capacity = *rule.BurstCapacity
		}
		refillPerSec := float64(rule.MaxRequests) / float64(rule.WindowSeconds)
		if refillPerSec <= 0 {
			refillPerSec = 1
		}
		ttl := rule.WindowSeconds*2 + 60
		res, err = tokenBucketScript.Run(ctx, l.Client, []string{key + ":tb"}, capacity, refillPerSec, ttl).Int64Slice()
	default:
		res, err = slidingWindowScript.Run(ctx, l.Client, []string{key}, rule.MaxRequests, rule.WindowSeconds).Int64Slice()
	}

	if err != nil {
		return gateway.RateLimitDecision{}, err
	}
	if len(res) < 4 {
		return gateway.RateLimitDecision{}, fmt.Errorf("unexpected redis script response")
	}

	return gateway.RateLimitDecision{
		Allowed:    res[0] == 1,
		Limit:      rule.MaxRequests,
		Remaining:  int(res[1]),
		ResetUnix:  res[2],
		RetryAfter: int(res[3]),
	}, nil
}

func filterMatchingRules(rules []models.RateLimitRule, key *models.APIKey, project *models.Project, route *models.UpstreamRoute) []models.RateLimitRule {
	var out []models.RateLimitRule
	for _, r := range rules {
		if r.ProjectID != nil && *r.ProjectID != project.ID {
			continue
		}
		if r.APIKeyID != nil && *r.APIKeyID != key.ID {
			continue
		}
		if r.EndpointID != nil && (route == nil || *r.EndpointID != route.ID) {
			continue
		}
		if r.Environment != nil && *r.Environment != "" && *r.Environment != project.Environment {
			continue
		}
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Priority > out[j].Priority
	})
	return out
}
