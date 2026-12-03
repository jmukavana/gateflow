package feature_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"go.laravel.com/config"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/services"
	"app/tests"
)

func TestGatewayEnforcesRateLimitsAndMonthlyQuota(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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

	owner := client.Create(factories.User)
	org, _ := actions.CreateOrganization(client.Context(), &owner, "RL Org", nil, "127.0.0.1")
	project, _ := actions.CreateProject(client.Context(), org.ID, owner.ID, "RL API", models.EnvProduction, upstream.URL, nil, 5000, 0, "127.0.0.1")
	_ = model.Create(client.Context(), &models.UpstreamRoute{
		UUID:         uuid.New(),
		ProjectID:    project.ID,
		Method:       "GET",
		PublicPath:   "/ping",
		UpstreamPath: "/ping",
		IsEnabled:    true,
	})

	// 1. Test Rate Limit = 2 RPM
	rpm := 2
	quota := int64(100)
	_, rlKey, err := actions.CreateAPIKey(client.Context(), actions.CreateAPIKeyParams{
		OrganizationID: org.ID,
		ProjectID:      project.ID,
		Name:           "RL Key",
		Environment:    "live",
		RateLimitRPM:   &rpm,
		MonthlyQuota:   &quota,
		ActorUserID:    owner.ID,
	}, config.From(client.Context()).App.Key)
	if err != nil {
		t.Fatal(err)
	}

	r1 := client.WithToken(rlKey).Get(fmt.Sprintf("/api/gw/%s/ping", project.Slug)).AssertOK()
	if r1.Header.Get("X-RateLimit-Limit") != "2" || r1.Header.Get("X-RateLimit-Remaining") != "1" {
		t.Fatalf("unexpected rate limit headers: limit=%s rem=%s", r1.Header.Get("X-RateLimit-Limit"), r1.Header.Get("X-RateLimit-Remaining"))
	}

	client.WithToken(rlKey).Get(fmt.Sprintf("/api/gw/%s/ping", project.Slug)).AssertOK()

	r3 := client.WithToken(rlKey).Get(fmt.Sprintf("/api/gw/%s/ping", project.Slug)).AssertStatus(http.StatusTooManyRequests)
	if r3.Header.Get("Retry-After") == "" {
		t.Fatal("expected Retry-After header on 429")
	}

	// 2. Test Monthly Quota = 2 (with high RPM)
	highRPM := 100
	smallQuota := int64(2)
	_, qKey, err := actions.CreateAPIKey(client.Context(), actions.CreateAPIKeyParams{
		OrganizationID: org.ID,
		ProjectID:      project.ID,
		Name:           "Quota Key",
		Environment:    "live",
		RateLimitRPM:   &highRPM,
		MonthlyQuota:   &smallQuota,
		ActorUserID:    owner.ID,
	}, config.From(client.Context()).App.Key)
	if err != nil {
		t.Fatal(err)
	}

	client.WithToken(qKey).Get(fmt.Sprintf("/api/gw/%s/ping", project.Slug)).AssertOK()
	client.WithToken(qKey).Get(fmt.Sprintf("/api/gw/%s/ping", project.Slug)).AssertOK()
	client.WithToken(qKey).Get(fmt.Sprintf("/api/gw/%s/ping", project.Slug)).AssertStatus(http.StatusTooManyRequests)
}
