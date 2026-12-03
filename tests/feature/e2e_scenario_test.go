package feature_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/google/uuid"
	"go.laravel.com/config"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/actions"
	"app/jobs"
	"app/mails"
	"app/models"
	"app/services"
	"app/tests"
)

func TestEndToEndDefinitionOfDoneScenario(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"payment_id":"pay_1","status":"succeeded"}`))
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

	queued := queuetest.New(client)
	emails := mailtest.New(client)

	// 1. User registers and creates an organization
	client.Post("/register", url.Values{
		"name":              {"Jane Founder"},
		"email":             {"jane@gateflow.dev"},
		"password":          {"securepass123"},
		"organization_name": {"GateFlow Startup"},
	}).AssertRedirect("/organizations")

	user, err := model.Query[models.User]().Where("email", "=", "jane@gateflow.dev").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	org, err := model.Query[models.Organization]().Where("owner_id", "=", user.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	// 2. Assign Free plan
	if _, err := actions.AssignPlanToOrganization(client.Context(), org.ID, "free"); err != nil {
		t.Fatal(err)
	}

	// 3. Create project & register upstream API route
	project, err := actions.CreateProject(client.Context(), org.ID, user.ID, "Payments API", models.EnvProduction, upstream.URL, nil, 5000, 1, "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	reqScopes := `["payments:read"]`
	if err := model.Create(client.Context(), &models.UpstreamRoute{
		UUID:           uuid.New(),
		ProjectID:      project.ID,
		Method:         "GET",
		PublicPath:     "/payments",
		UpstreamPath:   "/api/payments",
		RequiredScopes: &reqScopes,
		IsEnabled:      true,
	}); err != nil {
		t.Fatal(err)
	}

	// 4. Create client API key with scope and monthly quota = 5 (for deterministic 80% & 100% check)
	quota := int64(5)
	rpm := 60
	key, rawKey, err := actions.CreateAPIKey(client.Context(), actions.CreateAPIKeyParams{
		OrganizationID: org.ID,
		ProjectID:      project.ID,
		Name:           "Client Key",
		Environment:    "live",
		MonthlyQuota:   &quota,
		RateLimitRPM:   &rpm,
		Scopes:         []string{"payments:read"},
		ActorUserID:    user.ID,
	}, config.From(client.Context()).App.Key)
	if err != nil {
		t.Fatal(err)
	}

	// 5. Send 4 authenticated requests (80% of 5 = 4) and run worker jobs
	for i := range 4 {
		client.WithToken(rawKey).
			Get(fmt.Sprintf("/api/gw/%s/payments", project.Slug)).
			AssertOK()

		ev := jobs.RecordUsageEvent{
			EventID:        uuid.New(),
			RequestID:      fmt.Sprintf("e2e-%d", i),
			OrganizationID: org.ID,
			ProjectID:      project.ID,
			APIKeyID:       key.ID,
			Method:         "GET",
			MatchedRoute:   "/payments",
			StatusCode:     200,
			UpstreamStatus: 200,
			LatencyMS:      15,
			Environment:    models.EnvProduction,
			OccurredAt:     time.Now().UTC(),
		}
		client.Attempt(ev).AssertSucceeded()
	}

	queued.AssertPushed(func(j queuetest.Job[jobs.RecordUsageEvent]) bool {
		return j.Job.APIKeyID == key.ID
	})

	// 6. Verify 80% threshold email alert was sent
	emails.AssertSent(func(m mails.QuotaThresholdReached, email *mail.Email) bool {
		return m.ThresholdPercent == 80 && email.HasTo("jane@gateflow.dev")
	})

	// 7. Analytics visible in dashboard
	client.ActingAs(&user).Get("/dashboard").AssertOK().AssertInertia("Dashboard/Index")

	// 8. 5th request succeeds (100% of quota), 6th request rejected with 429
	client.WithToken(rawKey).Get(fmt.Sprintf("/api/gw/%s/payments", project.Slug)).AssertOK()
	client.WithToken(rawKey).Get(fmt.Sprintf("/api/gw/%s/payments", project.Slug)).AssertStatus(http.StatusTooManyRequests)

	// 9. Admin revokes the API key -> subsequent requests rejected with 401
	client.ActingAs(&user).
		Delete(fmt.Sprintf("/projects/%d/api-keys/%d", project.ID, key.ID)).
		AssertRedirect(fmt.Sprintf("/projects/%d", project.ID))

	client.WithToken(rawKey).
		Get(fmt.Sprintf("/api/gw/%s/payments", project.Slug)).
		AssertUnauthorized()
}
