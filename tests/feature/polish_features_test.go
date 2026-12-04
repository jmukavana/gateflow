package feature_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/jobs"
	"app/mails"
	"app/models"
	"app/services"
	"app/tests"
)

func TestExpiringAPIKeyJobSendsSingleAlert(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)

	owner := client.Create(factories.User)
	billingEmail := "ops@gateflow.dev"
	org, _ := actions.CreateOrganization(client.Context(), &owner, "Expiry Org", &billingEmail, "127.0.0.1")
	project, _ := actions.CreateProject(client.Context(), org.ID, owner.ID, "Expiry API", models.EnvProduction, "https://example.com", nil, 5000, 0, "127.0.0.1")

	soon := time.Now().UTC().Add(24 * time.Hour)
	_, _, err := actions.CreateAPIKey(client.Context(), actions.CreateAPIKeyParams{
		OrganizationID: org.ID,
		ProjectID:      project.ID,
		Name:           "Expiring Key",
		Environment:    "live",
		ExpiresAt:      &soon,
		ActorUserID:    owner.ID,
	}, config.From(client.Context()).App.Key)
	if err != nil {
		t.Fatal(err)
	}

	client.Attempt(jobs.CheckExpiringAPIKeys{WindowHours: 72}).AssertSucceeded()
	client.Attempt(jobs.CheckExpiringAPIKeys{WindowHours: 72}).AssertSucceeded()

	emails.AssertSent(func(m mails.APIKeyExpiringSoon, email *mail.Email) bool {
		return m.KeyName == "Expiring Key" && email.HasTo(billingEmail)
	})

	expiringCount := 0
	for _, em := range emails.Emails() {
		if strings.Contains(em.Subject, "expiring soon") {
			expiringCount++
		}
	}
	if expiringCount != 1 {
		t.Fatalf("expected exactly 1 expiring key alert across 2 runs, got %d", expiringCount)
	}
}

func TestKeyCacheInvalidationClientsPlanOpenAPIAndMetrics(t *testing.T) {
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
	org, _ := actions.CreateOrganization(client.Context(), &owner, "Polish Org", nil, "127.0.0.1")
	_ = actions.EnsureDefaultPlans(client.Context())
	proPlan, _ := model.Query[models.Plan]().Where("slug", "=", "pro").First(client.Context())

	// Switch org plan via settings handler + ManualProvider
	client.ActingAs(&owner).
		PutJSON("/settings/plan", map[string]any{"plan_id": proPlan.ID}).
		AssertRedirect("/settings")

	client.AssertDatabaseHas("subscriptions", db.Values{
		"organization_id": org.ID,
		"plan_id":         proPlan.ID,
		"status":          "active",
	})

	// Create API client
	client.ActingAs(&owner).
		Post("/clients", url.Values{
			"name":          {"Partner Mobile"},
			"contact_email": {"mobile@partner.dev"},
		}).
		AssertRedirect("/api-keys")

	client.AssertDatabaseHas("api_key_clients", db.Values{
		"organization_id": org.ID,
		"name":            "Partner Mobile",
	})

	// Update notification preferences
	client.ActingAs(&owner).
		PutJSON("/notifications/preferences", map[string]any{
			"email_enabled":   true,
			"webhook_enabled": false,
			"thresholds":      []int{50, 80, 90, 100},
		}).
		AssertRedirect("/notifications")

	// Create project + route + OpenAPI spec check
	project, _ := actions.CreateProject(client.Context(), org.ID, owner.ID, "Docs API", models.EnvProduction, upstream.URL, nil, 5000, 0, "127.0.0.1")
	_ = model.Create(client.Context(), &models.UpstreamRoute{
		UUID:         uuid.New(),
		ProjectID:    project.ID,
		Method:       "GET",
		PublicPath:   "/items",
		UpstreamPath: "/items",
		IsEnabled:    true,
	})

	specResp := client.ActingAs(&owner).Get(fmt.Sprintf("/projects/%d/openapi.json", project.ID)).AssertOK()
	var spec map[string]any
	if err := json.Unmarshal([]byte(specResp.Body), &spec); err != nil || spec["openapi"] != "3.0.3" {
		t.Fatalf("unexpected openapi response: %s", string(specResp.Body))
	}

	// Verify in-app platform docs & project-specific API docs (and cross-tenant 404)
	client.ActingAs(&owner).Get("/docs").AssertOK().AssertInertia("Docs/Index")
	client.ActingAs(&owner).Get(fmt.Sprintf("/projects/%d/docs", project.ID)).AssertOK().AssertInertia("Docs/Project")
	outsider := client.Create(factories.User)
	client.ActingAs(&outsider).Get(fmt.Sprintf("/projects/%d/docs", project.ID)).AssertNotFound()

	// Verify KeyCache populates Redis and invalidates immediately on revocation
	key, rawKey, _ := actions.CreateAPIKey(client.Context(), actions.CreateAPIKeyParams{
		OrganizationID: org.ID,
		ProjectID:      project.ID,
		Name:           "Cached Key",
		Environment:    "live",
		ActorUserID:    owner.ID,
	}, config.From(client.Context()).App.Key)

	client.WithToken(rawKey).Get(fmt.Sprintf("/api/gw/%s/items", project.Slug)).AssertOK()
	client.WithToken(rawKey).Get(fmt.Sprintf("/api/gw/%s/items", project.Slug)).AssertOK()

	client.ActingAs(&owner).
		Delete(fmt.Sprintf("/projects/%d/api-keys/%d", project.ID, key.ID)).
		AssertRedirect(fmt.Sprintf("/projects/%d", project.ID))

	// Must immediately fail with 401 even though Redis cache had 60s TTL
	client.WithToken(rawKey).Get(fmt.Sprintf("/api/gw/%s/items", project.Slug)).AssertUnauthorized()

	// Verify Prometheus /metrics endpoint exposes GateFlow counters
	metricsResp := client.Get("/metrics").AssertOK()
	if !strings.Contains(string(metricsResp.Body), "gateflow_gateway_requests_total") {
		t.Fatalf("expected prometheus metrics output, got: %s", string(metricsResp.Body))
	}
}
