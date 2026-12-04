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

// multiRuleScript evaluates N heterogeneous rate-limit rules in a SINGLE atomic Redis RTT.
// Phase 1 checks all rules without mutating state; if any rule rejects, no earlier rule's
// tokens are consumed. Phase 2 commits all rules only when every rule passes.
// KEYS[i] = scope key prefix for rule i (1..N)
// ARGV layout per rule (5 entries per rule):
//
//	algo (1=fixed_window, 2=sliding_window, 3=token_bucket), limit, window, burst, ttl
//
// Returns {allowed (1/0), winning_idx (1..N), remaining, reset_unix, retry_after_sec}
var multiRuleScript = redis.NewScript(`
local now = redis.call("TIME")
local now_sec = tonumber(now[1])
local now_us = tonumber(now[2])
local now_ms = now_sec * 1000 + math.floor(now_us / 1000)

local n = #KEYS
local states = {}

-- Phase 1: check all rules read-only
for i = 1, n do
  local base = (i - 1) * 5
  local algo = tonumber(ARGV[base + 1])
  local limit = tonumber(ARGV[base + 2])
  local window = tonumber(ARGV[base + 3])
  local burst = tonumber(ARGV[base + 4])
  local ttl = tonumber(ARGV[base + 5])

  if algo == 1 then
    local bucket = math.floor(now_sec / window)
    local reset = (bucket + 1) * window
    local k = KEYS[i] .. ":" .. bucket
    local cur = tonumber(redis.call("GET", k) or "0")
    if cur >= limit then
      local retry = reset - now_sec
      if retry < 1 then retry = 1 end
      return {0, i, 0, reset, retry}
    end
    states[i] = {algo = 1, k = k, ttl = window + 5, limit = limit, reset = reset}
  elseif algo == 3 then
    local k = KEYS[i] .. ":tb"
    local capacity = burst
    if capacity <= 0 then capacity = limit end
    local refill_per_sec = limit / window
    if refill_per_sec <= 0 then refill_per_sec = 1 end
    local refill_per_ms = refill_per_sec / 1000.0
    local vals = redis.call("HMGET", k, "tokens", "ts")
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
    local reset = now_sec + math.ceil((capacity - tokens) / refill_per_sec)
    if tokens < 1.0 then
      local retry = math.ceil((1.0 - tokens) / refill_per_sec)
      if retry < 1 then retry = 1 end
      return {0, i, 0, reset, retry}
    end
    states[i] = {algo = 3, k = k, tokens = tokens, ts = last_ts, ttl = ttl, reset = reset}
  else
    local window_ms = window * 1000
    local curr_bucket = math.floor(now_ms / window_ms)
    local prev_bucket = curr_bucket - 1
    local elapsed_ms = now_ms % window_ms
    local weight = (window_ms - elapsed_ms) / window_ms
    local curr_key = KEYS[i] .. ":sw:" .. curr_bucket
    local prev_key = KEYS[i] .. ":sw:" .. prev_bucket
    local curr_cnt = tonumber(redis.call("GET", curr_key) or "0")
    local prev_cnt = tonumber(redis.call("GET", prev_key) or "0")
    local est = curr_cnt + (prev_cnt * weight)
    local reset = math.ceil((curr_bucket + 1) * window_ms / 1000)
    if est + 1 > limit then
      local retry = math.ceil((window_ms - elapsed_ms) / 1000)
      if retry < 1 then retry = 1 end
      return {0, i, 0, reset, retry}
    end
    states[i] = {algo = 2, k = curr_key, prev = prev_cnt, weight = weight, ttl = window * 2 + 10, limit = limit, reset = reset}
  end
end

-- Phase 2: every rule passed, consume atomically and pick the tightest remaining quota
local best_idx = 1
local best_rem = 2147483647
local best_reset = 0

for i = 1, n do
  local st = states[i]
  local rem = 0
  if st.algo == 1 then
    local next_val = redis.call("INCR", st.k)
    if next_val == 1 then
      redis.call("EXPIRE", st.k, st.ttl)
    end
    rem = st.limit - next_val
  elseif st.algo == 3 then
    local tokens = st.tokens - 1.0
    redis.call("HMSET", st.k, "tokens", tostring(tokens), "ts", tostring(st.ts))
    redis.call("EXPIRE", st.k, st.ttl)
    rem = math.floor(tokens)
  else
    local new_cnt = redis.call("INCR", st.k)
    if new_cnt == 1 then
      redis.call("EXPIRE", st.k, st.ttl)
    end
    rem = math.floor(st.limit - (new_cnt + (st.prev * st.weight)))
  end
  if rem < 0 then rem = 0 end
  if rem < best_rem then
    best_rem = rem
    best_idx = i
    best_reset = st.reset
  end
end

return {1, best_idx, best_rem, best_reset, 0}
`)

type RedisLimiter struct {
	Client   *redis.Client
	FailOpen bool
	Config   *gateway.ConfigCache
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
	return l.evaluateRules(ctx, rules, nil, key, project, route)
}

// CheckWithSnapshot evaluates rate limits using rules & plans already cached inside
// ProjectSnapshot — zero PostgreSQL queries on steady-state Data Plane traffic.
func (l *RedisLimiter) CheckWithSnapshot(ctx context.Context, key *models.APIKey, snap *gateway.ProjectSnapshot, route *models.UpstreamRoute) (gateway.RateLimitDecision, error) {
	return l.evaluateRules(ctx, snap.Rules, snap.Plans, key, &snap.Project, route)
}

func (l *RedisLimiter) evaluateRules(ctx context.Context, rules []models.RateLimitRule, cachedPlans map[int64]models.Plan, key *models.APIKey, project *models.Project, route *models.UpstreamRoute) (gateway.RateLimitDecision, error) {
	matching := filterMatchingRules(rules, key, project, route)
	if len(matching) == 0 {
		rpm := 60
		if key.RateLimitRPM != nil && *key.RateLimitRPM > 0 {
			rpm = *key.RateLimitRPM
		} else if key.PlanID != nil {
			if p, ok := cachedPlans[*key.PlanID]; ok && p.RequestsPerMinute > 0 {
				rpm = p.RequestsPerMinute
			} else if l.Config != nil {
				if p, err := l.Config.GetPlan(ctx, *key.PlanID); err == nil && p != nil && p.RequestsPerMinute > 0 {
					rpm = p.RequestsPerMinute
				}
			} else if p, err := model.Find[models.Plan](ctx, *key.PlanID); err == nil && p.RequestsPerMinute > 0 {
				rpm = p.RequestsPerMinute
			}
		}
		keyID := key.ID
		matching = append(matching, models.RateLimitRule{
			ID:            0,
			APIKeyID:      &keyID,
			Algorithm:     models.AlgoSlidingWindow,
			MaxRequests:   rpm,
			WindowSeconds: 60,
		})
	}

	if l.Client == nil {
		if l.FailOpen {
			return gateway.RateLimitDecision{
				Allowed:       true,
				Limit:         matching[0].MaxRequests,
				Remaining:     matching[0].MaxRequests,
				WindowSeconds: matching[0].WindowSeconds,
				PolicyName:    policyNameForRule(matching[0]),
			}, nil
		}
		return gateway.RateLimitDecision{}, fmt.Errorf("redis client not configured")
	}

	keys := make([]string, len(matching))
	args := make([]any, 0, len(matching)*5)
	for i, rule := range matching {
		if rule.WindowSeconds <= 0 {
			rule.WindowSeconds = 60
			matching[i].WindowSeconds = 60
		}
		keys[i] = ScopeKeyForRule(rule, key, project, route)
		algoCode := 2
		switch rule.Algorithm {
		case models.AlgoFixedWindow:
			algoCode = 1
		case models.AlgoTokenBucket:
			algoCode = 3
		}
		burst := rule.MaxRequests
		if rule.BurstCapacity != nil && *rule.BurstCapacity > 0 {
			burst = *rule.BurstCapacity
		}
		ttl := rule.WindowSeconds*2 + 60
		args = append(args, algoCode, rule.MaxRequests, rule.WindowSeconds, burst, ttl)
	}

	res, err := multiRuleScript.Run(ctx, l.Client, keys, args...).Int64Slice()
	if err != nil {
		if l.FailOpen {
			return gateway.RateLimitDecision{
				Allowed:       true,
				Limit:         matching[0].MaxRequests,
				Remaining:     matching[0].MaxRequests,
				WindowSeconds: matching[0].WindowSeconds,
				PolicyName:    policyNameForRule(matching[0]),
			}, nil
		}
		return gateway.RateLimitDecision{}, err
	}
	if len(res) < 5 {
		return gateway.RateLimitDecision{}, fmt.Errorf("unexpected multi-rule redis script response")
	}

	idx := int(res[1]) - 1
	if idx < 0 || idx >= len(matching) {
		idx = 0
	}
	winRule := matching[idx]

	return gateway.RateLimitDecision{
		Allowed:       res[0] == 1,
		Limit:         winRule.MaxRequests,
		Remaining:     int(res[2]),
		ResetUnix:     res[3],
		RetryAfter:    int(res[4]),
		WindowSeconds: winRule.WindowSeconds,
		PolicyName:    policyNameForRule(winRule),
	}, nil
}

// ScopeKeyForRule constructs a Redis key that strictly matches the rule's target
// granularity so org-wide and project-wide ceilings are shared across all keys.
func ScopeKeyForRule(rule models.RateLimitRule, key *models.APIKey, project *models.Project, route *models.UpstreamRoute) string {
	switch {
	case rule.APIKeyID != nil || rule.ID == 0:
		return fmt.Sprintf("gf:rl:org:%d:key:%d:rule:%d", key.OrganizationID, key.ID, rule.ID)
	case rule.EndpointID != nil && route != nil:
		return fmt.Sprintf("gf:rl:org:%d:proj:%d:ep:%d:rule:%d", key.OrganizationID, project.ID, route.ID, rule.ID)
	case rule.ProjectID != nil:
		return fmt.Sprintf("gf:rl:org:%d:proj:%d:rule:%d", key.OrganizationID, project.ID, rule.ID)
	default:
		return fmt.Sprintf("gf:rl:org:%d:rule:%d", key.OrganizationID, rule.ID)
	}
}

func policyNameForRule(rule models.RateLimitRule) string {
	switch {
	case rule.ID == 0:
		return "default"
	case rule.APIKeyID != nil:
		return fmt.Sprintf("key-%d", rule.ID)
	case rule.EndpointID != nil:
		return fmt.Sprintf("route-%d", rule.ID)
	case rule.ProjectID != nil:
		return fmt.Sprintf("project-%d", rule.ID)
	default:
		return fmt.Sprintf("org-%d", rule.ID)
	}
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
		Allowed:       res[0] == 1,
		Limit:         rule.MaxRequests,
		Remaining:     int(res[1]),
		ResetUnix:     res[2],
		RetryAfter:    int(res[3]),
		WindowSeconds: rule.WindowSeconds,
		PolicyName:    policyNameForRule(rule),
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
