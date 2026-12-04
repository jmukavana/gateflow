package feature_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"go.laravel.com/config"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/services"
	"app/tests"
)

func TestGatewayConcurrentLoadBaseline(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer upstream.Close()

	client := tests.New(t)
	svcs := services.From(client.Context())
	svcs.Gateway.AllowLoopback = true
	if err := svcs.Redis.Ping(client.Context()).Err(); err != nil {
		t.Skipf("redis unavailable: %v", err)
	}
	_ = svcs.Redis.FlushDB(client.Context()).Err()
	t.Cleanup(func() {
		_ = svcs.Redis.FlushDB(context.Background()).Err()
	})
	_ = queuetest.New(client)

	owner := client.Create(factories.User)
	org, _ := actions.CreateOrganization(client.Context(), &owner, "Load Org", nil, "127.0.0.1")
	project, _ := actions.CreateProject(client.Context(), org.ID, owner.ID, "Load API", models.EnvProduction, upstream.URL, nil, 5000, 0, "127.0.0.1")
	_ = model.Create(client.Context(), &models.UpstreamRoute{
		UUID:         uuid.New(),
		ProjectID:    project.ID,
		Method:       "GET",
		PublicPath:   "/health",
		UpstreamPath: "/health",
		IsEnabled:    true,
	})

	highRPM := 10000
	highQuota := int64(100000)
	_, rawKey, err := actions.CreateAPIKey(client.Context(), actions.CreateAPIKeyParams{
		OrganizationID: org.ID,
		ProjectID:      project.ID,
		Name:           "Load Key",
		Environment:    "live",
		RateLimitRPM:   &highRPM,
		MonthlyQuota:   &highQuota,
		ActorUserID:    owner.ID,
	}, config.From(client.Context()).App.Key)
	if err != nil {
		t.Fatal(err)
	}

	const totalRequests = 120
	const workers = 8
	latencies := make([]time.Duration, totalRequests)
	var errorsCount atomic.Int64

	targetPath := fmt.Sprintf("/api/gw/%s/health", project.Slug)
	start := time.Now()
	var wg sync.WaitGroup
	ch := make(chan int, totalRequests)
	for i := range totalRequests {
		ch <- i
	}
	close(ch)

	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for idx := range ch {
				reqStart := time.Now()
				resp := client.WithToken(rawKey).Get(targetPath)
				latencies[idx] = time.Since(reqStart)
				if resp.Status != http.StatusOK {
					errorsCount.Add(1)
				}
			}
		}()
	}
	wg.Wait()
	elapsed := time.Since(start)

	if errorsCount.Load() > 0 {
		t.Fatalf("expected 0 errors in load baseline, got %d", errorsCount.Load())
	}

	slices.Sort(latencies)
	p50 := latencies[int(float64(len(latencies))*0.50)]
	p95 := latencies[int(float64(len(latencies))*0.95)]
	p99 := latencies[int(float64(len(latencies))*0.99)]
	rps := float64(totalRequests) / elapsed.Seconds()

	t.Logf("LOAD BASELINE: %d reqs (%d workers) in %s | RPS=%.1f | p50=%s | p95=%s | p99=%s | err=0%%",
		totalRequests, workers, elapsed.Round(time.Millisecond), rps, p50.Round(time.Microsecond), p95.Round(time.Microsecond), p99.Round(time.Microsecond))
}
