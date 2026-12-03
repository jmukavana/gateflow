package feature_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"go.laravel.com/config"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/services"
	"app/tests"
)

func TestGatewayProxiesAuthenticatedRequestsAndEnforcesSecurity(t *testing.T) {
	var seenAuthHeader string
	var seenBody string
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenAuthHeader = r.Header.Get("Authorization")
		b, _ := io.ReadAll(r.Body)
		seenBody = string(b)
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Upstream-Echo", r.URL.Path+"?"+r.URL.RawQuery)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer upstream.Close()

	client := tests.New(t)
	// Allow loopback only for this httptest.Server test; a separate test verifies SSRF blocking
	services.From(client.Context()).Gateway.AllowLoopback = true

	owner := client.Create(factories.User)
	org, err := actions.CreateOrganization(client.Context(), &owner, "GW Org", nil, "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	project, err := actions.CreateProject(client.Context(), org.ID, owner.ID, "Pay API", models.EnvProduction, upstream.URL, nil, 5000, 1, "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}

	reqScopes := `["payments:read"]`
	if err := model.Create(client.Context(), &models.UpstreamRoute{
		UUID:           uuid.New(),
		ProjectID:      project.ID,
		Method:         "GET",
		PublicPath:     "/payments/{id}",
		UpstreamPath:   "/api/payments/{id}",
		RequiredScopes: &reqScopes,
		IsEnabled:      true,
	}); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.UpstreamRoute{
		UUID:         uuid.New(),
		ProjectID:    project.ID,
		Method:       "POST",
		PublicPath:   "/payments",
		UpstreamPath: "/api/payments",
		IsEnabled:    true,
	}); err != nil {
		t.Fatal(err)
	}

	pepper := config.From(client.Context()).App.Key
	_, readKey, err := actions.CreateAPIKey(client.Context(), actions.CreateAPIKeyParams{
		OrganizationID: org.ID,
		ProjectID:      project.ID,
		Name:           "Read Key",
		Environment:    "live",
		Scopes:         []string{"payments:read"},
		ActorUserID:    owner.ID,
	}, pepper)
	if err != nil {
		t.Fatal(err)
	}

	_, noScopeKey, err := actions.CreateAPIKey(client.Context(), actions.CreateAPIKeyParams{
		OrganizationID: org.ID,
		ProjectID:      project.ID,
		Name:           "No Scope Key",
		Environment:    "live",
		Scopes:         []string{"users:read"},
		ActorUserID:    owner.ID,
	}, pepper)
	if err != nil {
		t.Fatal(err)
	}

	// 1. Missing API key -> 401
	client.Get(fmt.Sprintf("/api/gw/%s/payments/123", project.Slug)).AssertUnauthorized()

	// 2. Invalid API key -> 401
	client.WithToken("gf_live_invalid_secret").
		Get(fmt.Sprintf("/api/gw/%s/payments/123", project.Slug)).
		AssertUnauthorized()

	// 3. Insufficient scope -> 403
	client.WithToken(noScopeKey).
		Get(fmt.Sprintf("/api/gw/%s/payments/123", project.Slug)).
		AssertForbidden()

	// 4. Unknown route -> 404
	client.WithToken(readKey).
		Get(fmt.Sprintf("/api/gw/%s/unknown", project.Slug)).
		AssertNotFound()

	// 5. Happy path GET with path param and query string; Authorization header stripped
	resp := client.WithToken(readKey).
		Get(fmt.Sprintf("/api/gw/%s/payments/pay_42?expand=customer", project.Slug)).
		AssertOK()

	if resp.Header.Get("X-Upstream-Echo") != "/api/payments/pay_42?expand=customer" {
		t.Fatalf("unexpected upstream echo: %q", resp.Header.Get("X-Upstream-Echo"))
	}
	if seenAuthHeader != "" {
		t.Fatalf("expected API key Authorization header to be stripped before upstream, got %q", seenAuthHeader)
	}

	// 6. Happy path POST forwarding JSON body
	client.WithToken(readKey).
		PostJSON(fmt.Sprintf("/api/gw/%s/payments", project.Slug), map[string]any{"amount": 1000}).
		AssertOK()

	var decoded map[string]any
	if err := json.Unmarshal([]byte(seenBody), &decoded); err != nil || decoded["amount"] != float64(1000) {
		t.Fatalf("expected forwarded JSON body, got %q", seenBody)
	}
}

func TestGatewayBlocksSSRFToLoopbackAndMetadata(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer upstream.Close()

	client := tests.New(t)
	// Ensure AllowLoopback is false (default)
	services.From(client.Context()).Gateway.AllowLoopback = false

	owner := client.Create(factories.User)
	org, _ := actions.CreateOrganization(client.Context(), &owner, "SSRF Org", nil, "127.0.0.1")
	project, _ := actions.CreateProject(client.Context(), org.ID, owner.ID, "SSRF API", models.EnvProduction, upstream.URL, nil, 1000, 0, "127.0.0.1")
	_ = model.Create(client.Context(), &models.UpstreamRoute{
		UUID:         uuid.New(),
		ProjectID:    project.ID,
		Method:       "GET",
		PublicPath:   "/meta",
		UpstreamPath: "/latest/meta-data",
		IsEnabled:    true,
	})

	pepper := config.From(client.Context()).App.Key
	_, rawKey, _ := actions.CreateAPIKey(client.Context(), actions.CreateAPIKeyParams{
		OrganizationID: org.ID,
		ProjectID:      project.ID,
		Name:           "SSRF Key",
		Environment:    "live",
		ActorUserID:    owner.ID,
	}, pepper)

	// Should be blocked with 502 Bad Gateway (never reaches 127.0.0.1 upstream)
	client.WithToken(rawKey).
		Get(fmt.Sprintf("/api/gw/%s/meta", project.Slug)).
		AssertStatus(http.StatusBadGateway)
}

func TestGatewayHandlesUpstreamTimeout(t *testing.T) {
	slowUpstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(300 * time.Millisecond):
			w.WriteHeader(http.StatusOK)
		case <-r.Context().Done():
		}
	}))
	defer slowUpstream.Close()

	client := tests.New(t)
	services.From(client.Context()).Gateway.AllowLoopback = true

	owner := client.Create(factories.User)
	org, _ := actions.CreateOrganization(client.Context(), &owner, "Timeout Org", nil, "127.0.0.1")
	project, _ := actions.CreateProject(client.Context(), org.ID, owner.ID, "Slow API", models.EnvProduction, slowUpstream.URL, nil, 50, 0, "127.0.0.1")
	_ = model.Create(client.Context(), &models.UpstreamRoute{
		UUID:         uuid.New(),
		ProjectID:    project.ID,
		Method:       "GET",
		PublicPath:   "/slow",
		UpstreamPath: "/slow",
		IsEnabled:    true,
	})

	pepper := config.From(client.Context()).App.Key
	_, rawKey, _ := actions.CreateAPIKey(client.Context(), actions.CreateAPIKeyParams{
		OrganizationID: org.ID,
		ProjectID:      project.ID,
		Name:           "Slow Key",
		Environment:    "live",
		ActorUserID:    owner.ID,
	}, pepper)

	client.WithToken(rawKey).
		Get(fmt.Sprintf("/api/gw/%s/slow", project.Slug)).
		AssertStatus(http.StatusGatewayTimeout)
}
