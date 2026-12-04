package services

import (
	"context"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/services/gateway"
	"app/services/ratelimit"
	"app/support/billing"
)

type Services struct {
	Redis        *redis.Client
	Gateway      *gateway.Engine
	Billing      billing.Provider
	MetricsToken string
}

func New(env *config.Env, app *laravel.App) Services {
	redisURL := env.String("REDIS_URL", "redis://127.0.0.1:6380")
	opts, err := redis.ParseURL(redisURL)
	if err != nil {
		opts = &redis.Options{Addr: "127.0.0.1:6380"}
	}
	rdb := redis.NewClient(opts)

	failOpen := env.Bool("GATEWAY_REDIS_FAIL_OPEN", false)
	cfgCache := gateway.NewConfigCache(rdb, 15*time.Second, 60*time.Second)

	limiter := ratelimit.NewRedisLimiter(rdb, failOpen)
	limiter.Config = cfgCache

	quotas := ratelimit.NewRedisQuotaManager(rdb, failOpen)
	quotas.Config = cfgCache

	concurrency := ratelimit.NewRedisConcurrencyLimiter(rdb, failOpen, cfgCache)

	engine := gateway.NewEngine(env.String("APP_KEY", ""), false)
	if rawLegacy := strings.TrimSpace(env.String("GATEWAY_KEY_PEPPERS_LEGACY", "")); rawLegacy != "" {
		for _, p := range strings.Split(rawLegacy, ",") {
			if p = strings.TrimSpace(p); p != "" {
				engine.LegacyPeppers = append(engine.LegacyPeppers, p)
			}
		}
	}
	engine.Keys = gateway.NewKeyCache(rdb, 60*time.Second)
	engine.Config = cfgCache
	engine.Limiter = limiter
	engine.Quotas = quotas
	engine.Concurrency = concurrency
	engine.Idempotency = gateway.NewIdempotencyStore(rdb)
	engine.Publisher = queueUsagePublisher{}
	engine.Alerts = queueAlertPublisher{}

	return Services{
		Redis:        rdb,
		Gateway:      engine,
		Billing:      billing.ManualProvider{},
		MetricsToken: env.String("METRICS_TOKEN", ""),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
