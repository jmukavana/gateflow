package ratelimit_test

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"

	"app/models"
	"app/services/ratelimit"
)

func testRedisClient(t *testing.T) *redis.Client {
	t.Helper()
	rdb := redis.NewClient(&redis.Options{
		Addr: "127.0.0.1:6380",
		DB:   15,
	})
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := rdb.Ping(ctx).Err(); err != nil {
		t.Skipf("redis unavailable on 127.0.0.1:6380: %v", err)
	}
	t.Cleanup(func() {
		_ = rdb.FlushDB(context.Background()).Err()
		_ = rdb.Close()
	})
	return rdb
}

func TestRedisAlgorithmsConcurrentEnforcement(t *testing.T) {
	rdb := testRedisClient(t)
	limiter := ratelimit.NewRedisLimiter(rdb, false)
	ctx := context.Background()

	algos := []string{
		models.AlgoFixedWindow,
		models.AlgoSlidingWindow,
		models.AlgoTokenBucket,
	}

	for _, algo := range algos {
		t.Run(algo, func(t *testing.T) {
			key := fmt.Sprintf("test:rl:%s:%d", algo, time.Now().UnixNano())
			rule := models.RateLimitRule{
				Algorithm:     algo,
				MaxRequests:   5,
				WindowSeconds: 60,
			}

			var allowed int64
			var wg sync.WaitGroup
			for range 12 {
				wg.Add(1)
				go func() {
					defer wg.Done()
					dec, err := limiter.EvalRule(ctx, key, rule)
					if err != nil {
						t.Errorf("unexpected error: %v", err)
						return
					}
					if dec.Allowed {
						atomic.AddInt64(&allowed, 1)
					}
				}()
			}
			wg.Wait()

			if allowed != 5 {
				t.Fatalf("expected exactly 5 allowed requests for %s, got %d", algo, allowed)
			}
		})
	}
}

func TestRedisFailClosedWhenUnavailable(t *testing.T) {
	rdb := redis.NewClient(&redis.Options{
		Addr:        "127.0.0.1:59999",
		DialTimeout: 100 * time.Millisecond,
		MaxRetries:  0,
	})
	defer rdb.Close()

	limiter := ratelimit.NewRedisLimiter(rdb, false)
	_, err := limiter.EvalRule(context.Background(), "test:down", models.RateLimitRule{
		Algorithm:     models.AlgoFixedWindow,
		MaxRequests:   10,
		WindowSeconds: 60,
	})
	if err == nil {
		t.Fatal("expected fail-closed error when Redis is unreachable")
	}
}
