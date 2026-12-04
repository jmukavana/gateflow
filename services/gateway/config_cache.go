package gateway

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"golang.org/x/sync/singleflight"

	"app/models"
	"app/services/metrics"
)

const configInvalidateChannel = "gf:cfg:invalidate"

// ProjectSnapshot bundles all Control Plane metadata needed to process a gateway
// request without touching PostgreSQL on the hot path.
type ProjectSnapshot struct {
	Project   models.Project           `json:"project"`
	Routes    []models.UpstreamRoute   `json:"routes"`
	Upstreams []models.ProjectUpstream `json:"upstreams"`
	Rules     []models.RateLimitRule   `json:"rules"`
	Plans     map[int64]models.Plan    `json:"plans"`
}

type l1Entry struct {
	snapshot  *ProjectSnapshot
	expiresAt time.Time
}

type planL1Entry struct {
	plan      *models.Plan
	expiresAt time.Time
}

// ConfigCache provides 2-tier (L1 in-memory + L2 Redis) snapshot caching with
// singleflight stampede protection and Redis Pub/Sub cross-node invalidation.
type ConfigCache struct {
	Client *redis.Client
	L1TTL  time.Duration
	L2TTL  time.Duration

	l1      sync.Map // key: "orgID:slug" -> l1Entry
	plansL1 sync.Map // key: planID (int64) -> planL1Entry
	sf      singleflight.Group
	planSF  singleflight.Group
	subOnce sync.Once
}

func NewConfigCache(client *redis.Client, l1TTL, l2TTL time.Duration) *ConfigCache {
	if l1TTL <= 0 {
		l1TTL = 15 * time.Second
	}
	if l2TTL <= 0 {
		l2TTL = 60 * time.Second
	}
	return &ConfigCache{
		Client: client,
		L1TTL:  l1TTL,
		L2TTL:  l2TTL,
	}
}

// StartInvalidationSubscriber listens on Redis Pub/Sub so horizontal Data Plane
// replicas immediately drop stale L1 entries when the Control Plane mutates config.
func (c *ConfigCache) StartInvalidationSubscriber(ctx context.Context) {
	if c == nil || c.Client == nil {
		return
	}
	c.subOnce.Do(func() {
		go func() {
			pubsub := c.Client.Subscribe(ctx, configInvalidateChannel)
			defer pubsub.Close()
			ch := pubsub.Channel()
			for {
				select {
				case <-ctx.Done():
					return
				case msg, ok := <-ch:
					if !ok {
						return
					}
					c.purgeLocal(msg.Payload)
				}
			}
		}()
	})
}

func (c *ConfigCache) purgeLocal(key string) {
	if key == "*" || key == "" {
		c.l1.Range(func(k, _ any) bool {
			c.l1.Delete(k)
			return true
		})
		c.plansL1.Range(func(k, _ any) bool {
			c.plansL1.Delete(k)
			return true
		})
		return
	}
	// If payload is "org:<id>", purge every cached project belonging to that org.
	if len(key) > 4 && key[:4] == "org:" {
		prefix := key[4:] + ":"
		c.l1.Range(func(k, _ any) bool {
			if ks, ok := k.(string); ok && len(ks) >= len(prefix) && ks[:len(prefix)] == prefix {
				c.l1.Delete(k)
			}
			return true
		})
		return
	}
	c.l1.Delete(key)
}

func (c *ConfigCache) GetProjectSnapshot(ctx context.Context, orgID int64, slug string) (*ProjectSnapshot, error) {
	localKey := fmt.Sprintf("%d:%s", orgID, slug)
	now := time.Now()

	if c != nil {
		if raw, ok := c.l1.Load(localKey); ok {
			entry := raw.(l1Entry)
			if now.Before(entry.expiresAt) {
				metrics.Default.ConfigCacheHits.Add(1)
				return entry.snapshot, nil
			}
			c.l1.Delete(localKey)
		}
	}

	if c == nil {
		return loadProjectSnapshotFromDB(ctx, orgID, slug)
	}

	v, err, _ := c.sf.Do(localKey, func() (any, error) {
		redisKey := "gf:projcfg:" + localKey
		if c.Client != nil {
			if raw, err := c.Client.Get(ctx, redisKey).Bytes(); err == nil {
				var snap ProjectSnapshot
				if json.Unmarshal(raw, &snap) == nil && snap.Project.ID > 0 {
					c.l1.Store(localKey, l1Entry{snapshot: &snap, expiresAt: time.Now().Add(c.L1TTL)})
					metrics.Default.ConfigCacheHits.Add(1)
					return &snap, nil
				}
			}
		}

		metrics.Default.ConfigCacheMisses.Add(1)
		snap, err := loadProjectSnapshotFromDB(ctx, orgID, slug)
		if err != nil {
			return nil, err
		}

		c.l1.Store(localKey, l1Entry{snapshot: snap, expiresAt: time.Now().Add(c.L1TTL)})
		if c.Client != nil {
			if encoded, err := json.Marshal(snap); err == nil {
				_ = c.Client.Set(ctx, redisKey, encoded, c.L2TTL).Err()
			}
		}
		return snap, nil
	})
	if err != nil {
		return nil, err
	}
	return v.(*ProjectSnapshot), nil
}

func (c *ConfigCache) GetPlan(ctx context.Context, planID int64) (*models.Plan, error) {
	if planID <= 0 {
		return nil, nil
	}
	if c != nil {
		if raw, ok := c.plansL1.Load(planID); ok {
			entry := raw.(planL1Entry)
			if time.Now().Before(entry.expiresAt) {
				return entry.plan, nil
			}
			c.plansL1.Delete(planID)
		}
	}

	load := func() (*models.Plan, error) {
		p, err := model.Find[models.Plan](ctx, planID)
		if err != nil {
			return nil, err
		}
		return &p, nil
	}

	if c == nil {
		return load()
	}

	v, err, _ := c.planSF.Do(fmt.Sprintf("plan:%d", planID), func() (any, error) {
		redisKey := fmt.Sprintf("gf:plan:%d", planID)
		if c.Client != nil {
			if raw, err := c.Client.Get(ctx, redisKey).Bytes(); err == nil {
				var p models.Plan
				if json.Unmarshal(raw, &p) == nil && p.ID > 0 {
					c.plansL1.Store(planID, planL1Entry{plan: &p, expiresAt: time.Now().Add(c.L1TTL)})
					return &p, nil
				}
			}
		}
		p, err := load()
		if err != nil {
			return nil, err
		}
		c.plansL1.Store(planID, planL1Entry{plan: p, expiresAt: time.Now().Add(c.L1TTL)})
		if c.Client != nil {
			if encoded, err := json.Marshal(p); err == nil {
				_ = c.Client.Set(ctx, redisKey, encoded, c.L2TTL).Err()
			}
		}
		return p, nil
	})
	if err != nil {
		return nil, err
	}
	return v.(*models.Plan), nil
}

func (c *ConfigCache) InvalidateProject(ctx context.Context, orgID int64, slug string) {
	if c == nil || slug == "" {
		return
	}
	localKey := fmt.Sprintf("%d:%s", orgID, slug)
	c.l1.Delete(localKey)
	if c.Client != nil {
		_ = c.Client.Del(ctx, "gf:projcfg:"+localKey).Err()
		_ = c.Client.Publish(ctx, configInvalidateChannel, localKey).Err()
	}
}

func (c *ConfigCache) InvalidateOrganization(ctx context.Context, orgID int64) {
	if c == nil || orgID <= 0 {
		return
	}
	orgToken := fmt.Sprintf("org:%d", orgID)
	c.purgeLocal(orgToken)
	if c.Client != nil {
		// Delete cached project snapshots for this org from Redis.
		pattern := fmt.Sprintf("gf:projcfg:%d:*", orgID)
		iter := c.Client.Scan(ctx, 0, pattern, 100).Iterator()
		var keys []string
		for iter.Next(ctx) {
			keys = append(keys, iter.Val())
		}
		if len(keys) > 0 {
			_ = c.Client.Del(ctx, keys...).Err()
		}
		_ = c.Client.Publish(ctx, configInvalidateChannel, orgToken).Err()
	}
}

func (c *ConfigCache) ClearLocal() {
	if c == nil {
		return
	}
	c.purgeLocal("*")
}

func loadProjectSnapshotFromDB(ctx context.Context, orgID int64, slug string) (*ProjectSnapshot, error) {
	project, err := model.Query[models.Project]().
		Where("slug", "=", slug).
		Where("organization_id", "=", orgID).
		Where("status", "=", models.ProjectActive).
		First(ctx)
	if err != nil {
		return nil, err
	}

	routes, err := model.Query[models.UpstreamRoute]().
		Where("project_id", "=", project.ID).
		Where("is_enabled", "=", true).
		Get(ctx)
	if err != nil {
		return nil, err
	}

	upstreams, _ := model.Query[models.ProjectUpstream]().
		Where("project_id", "=", project.ID).
		Where("is_active", "=", true).
		OrderBy("id").
		Get(ctx)

	rules, err := model.Query[models.RateLimitRule]().
		Where("organization_id", "=", orgID).
		Where("is_enabled", "=", true).
		Get(ctx)
	if err != nil {
		return nil, err
	}

	plansList, err := model.Query[models.Plan]().Get(ctx)
	plans := make(map[int64]models.Plan, len(plansList))
	if err == nil {
		for _, p := range plansList {
			plans[p.ID] = p
		}
	}

	return &ProjectSnapshot{
		Project:   project,
		Routes:    routes,
		Upstreams: upstreams,
		Rules:     rules,
		Plans:     plans,
	}, nil
}

func IsNotFound(err error) bool {
	var notFound *db.NotFoundError
	return errors.As(err, &notFound)
}
