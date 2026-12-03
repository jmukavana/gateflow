package feature_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/actions"
	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/services"
	"app/tests"
)

func TestGatewayDispatchesUsageEventAndWorkerIsIdempotent(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"created":true}`))
	}))
	defer upstream.Close()

	client := tests.New(t)
	svcs := services.From(client.Context())
	svcs.Gateway.AllowLoopback = true
	if err := svcs.Redis.Ping(client.Context()).Err(); err != nil {
		t.Skipf("redis unavailable: %v", err)
	}
	t.Cleanup(func() {
		_ = svcs.Redis.FlushDB(client.Context()).Err()
	})

	queued := queuetest.New(client)

	owner := client.Create(factories.User)
	org, _ := actions.CreateOrganization(client.Context(), &owner, "Analytics Org", nil, "127.0.0.1")
	project, _ := actions.CreateProject(client.Context(), org.ID, owner.ID, "Orders API", models.EnvProduction, upstream.URL, nil, 5000, 0, "127.0.0.1")
	_ = model.Create(client.Context(), &models.UpstreamRoute{
		UUID:         uuid.New(),
		ProjectID:    project.ID,
		Method:       "POST",
		PublicPath:   "/orders",
		UpstreamPath: "/orders",
		IsEnabled:    true,
	})

	_, rawKey, _ := actions.CreateAPIKey(client.Context(), actions.CreateAPIKeyParams{
		OrganizationID: org.ID,
		ProjectID:      project.ID,
		Name:           "Orders Key",
		Environment:    "live",
		ActorUserID:    owner.ID,
	}, config.From(client.Context()).App.Key)

	client.WithToken(rawKey).
		PostJSON(fmt.Sprintf("/api/gw/%s/orders", project.Slug), map[string]any{"item": "book"}).
		AssertStatus(http.StatusCreated)

	queued.AssertPushed(func(job queuetest.Job[jobs.RecordUsageEvent]) bool {
		return job.Job.ProjectID == project.ID && job.Job.StatusCode == http.StatusCreated
	})

	// Execute job directly twice with the same EventID -> idempotent!
	keyRow, _ := model.Query[models.APIKey]().Where("project_id", "=", project.ID).First(client.Context())
	evID := uuid.New()
	job := jobs.RecordUsageEvent{
		EventID:        evID,
		RequestID:      "req-1",
		OrganizationID: org.ID,
		ProjectID:      project.ID,
		APIKeyID:       keyRow.ID,
		Method:         "POST",
		MatchedRoute:   "/orders",
		StatusCode:     201,
		UpstreamStatus: 201,
		LatencyMS:      42,
		ResponseBytes:  16,
		Environment:    models.EnvProduction,
		OccurredAt:     time.Now().UTC(),
	}

	client.Attempt(job).AssertSucceeded()
	client.Attempt(job).AssertSucceeded()

	client.AssertDatabaseCount("request_events", 1)
	client.AssertDatabaseHas("endpoint_metrics", db.Values{
		"project_id":     project.ID,
		"matched_route":  "/orders",
		"total_requests": 1,
	})

	summary, err := actions.QueryAnalyticsSummary(client.Context(), actions.AnalyticsFilter{OrganizationID: org.ID})
	if err != nil {
		t.Fatal(err)
	}
	if summary.TotalRequests != 1 || summary.SuccessRequests != 1 || summary.P50LatencyMS != 42 {
		t.Fatalf("unexpected analytics summary: %+v", summary)
	}

	client.ActingAs(&owner).Get("/analytics").AssertOK().AssertInertia("Analytics/Index")
}
