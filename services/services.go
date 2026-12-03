package services

import (
	"context"

	"github.com/redis/go-redis/v9"
	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/actions"
	"app/services/gateway"
	"app/services/ratelimit"
)

type Services struct {
	Redis   *redis.Client
	Gateway *gateway.Engine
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
	engine.Limiter = ratelimit.NewRedisLimiter(rdb, failOpen)
	engine.Quotas = ratelimit.NewRedisQuotaManager(rdb, failOpen)
	engine.Publisher = actions.QueueUsagePublisher{}

	return Services{
		Redis:   rdb,
		Gateway: engine,
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
