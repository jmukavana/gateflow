package services

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/services/gateway"
	"app/services/ratelimit"
	"app/support/billing"
)

type Services struct {
	Redis   *redis.Client
	Gateway *gateway.Engine
	Billing billing.Provider
}

func New(env *config.Env, app *laravel.App) Services {
	redisURL := env.String("REDIS_URL", "redis://127.0.0.1:6380")
	opts, err := redis.ParseURL(redisURL)
	if err != nil {
		opts = &redis.Options{Addr: "127.0.0.1:6380"}
	}
	rdb := redis.NewClient(opts)

	failOpen := env.Bool("GATEWAY_REDIS_FAIL_OPEN", false)
	engine := gateway.NewEngine(env.String("APP_KEY", ""), false)
	engine.Keys = gateway.NewKeyCache(rdb, 60*time.Second)
	engine.Limiter = ratelimit.NewRedisLimiter(rdb, failOpen)
	engine.Quotas = ratelimit.NewRedisQuotaManager(rdb, failOpen)
	engine.Publisher = queueUsagePublisher{}

	return Services{
		Redis:   rdb,
		Gateway: engine,
		Billing: billing.ManualProvider{},
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
