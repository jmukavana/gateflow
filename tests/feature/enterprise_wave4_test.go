package feature_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestManagementAPITokensAndDeclarativeEndpoints(t *testing.T) {
	client := tests.New(t)
	ownerA := client.Create(factories.User)
	ownerB := client.Create(factories.User)

	orgA, _ := actions.CreateOrganization(client.Context(), &ownerA, "Org Alpha", nil, "127.0.0.1")
	orgB, _ := actions.CreateOrganization(client.Context(), &ownerB, "Org Beta", nil, "127.0.0.1")
	projectB, _ := actions.CreateProject(client.Context(), orgB.ID, ownerB.ID, "Beta Secret API", models.EnvProduction, "https://beta.example.com", nil, 5000, 0, "127.0.0.1")

	// 1. Issue management token through Control Plane Settings handler
	client.ActingAs(&ownerA).
		PostJSON("/settings/tokens", map[string]any{
			"name":   "Terraform GitOps",
			"scopes": []string{"projects:read", "projects:write", "routes:read", "routes:write", "audit:read"},
		}).
		AssertRedirect("/settings")

	client.AssertDatabaseHas("organization_tokens", db.Values{
		"organization_id": orgA.ID,
		"name":            "Terraform GitOps",
	})

	// 2. Programmatically mint token for API v1 calls (and test scope + missing token errors)
	tokModel, rawToken, err := actions.CreateOrganizationToken(
		client.Context(),
		orgA.ID,
		ownerA.ID,
		"CI Pipeline",
		[]string{"projects:read", "projects:write", "routes:read", "routes:write", "audit:read"},
		nil,
		"127.0.0.1",
		config.From(client.Context()).App.Key,
	)
	if err != nil {
		t.Fatal(err)
	}

	// Missing token -> 401
	client.Get("/api/v1/projects").AssertUnauthorized()

	// Create project declaratively via POST /api/v1/projects
	createResp := client.WithToken(rawToken).
		PostJSON("/api/v1/projects", map[string]any{
			"name":              "Orders API",
			"environment":       "production",
			"upstream_base_url": "https://orders.internal.example.com",
		}).
		AssertStatus(http.StatusCreated)

	var createdProj struct {
		Data models.Project `json:"data"`
	}
	if err := json.Unmarshal([]byte(createResp.Body), &createdProj); err != nil || createdProj.Data.ID == 0 {
		t.Fatalf("unexpected create project response: %s", createResp.Body)
	}

	// List projects via GET /api/v1/projects (must only see Org Alpha, never Org Beta)
	listResp := client.WithToken(rawToken).Get("/api/v1/projects").AssertOK()
	var listed struct {
		Data []models.Project `json:"data"`
	}
	if err := json.Unmarshal([]byte(listResp.Body), &listed); err != nil || len(listed.Data) != 1 || listed.Data[0].ID != createdProj.Data.ID {
		t.Fatalf("expected only Org Alpha project, got %s", listResp.Body)
	}

	// Cross-tenant access to Org Beta's project routes must return 404
	client.WithToken(rawToken).Get(fmt.Sprintf("/api/v1/projects/%d/routes", projectB.ID)).AssertNotFound()

	// Create route & weighted upstream declaratively
	client.WithToken(rawToken).
		PostJSON(fmt.Sprintf("/api/v1/projects/%d/routes", createdProj.Data.ID), map[string]any{
			"method":          "GET",
			"public_path":     "/orders/{id}",
			"upstream_path":   "/v1/orders/{id}",
			"required_scopes": []string{"orders:read"},
		}).
		AssertStatus(http.StatusCreated)

	client.WithToken(rawToken).
		PostJSON(fmt.Sprintf("/api/v1/projects/%d/upstreams", createdProj.Data.ID), map[string]any{
			"name":   "Orders Canary",
			"url":    "https://orders-canary.internal.example.com",
			"weight": 20,
		}).
		AssertStatus(http.StatusCreated)

	client.WithToken(rawToken).Get(fmt.Sprintf("/api/v1/projects/%d/routes", createdProj.Data.ID)).AssertOK()
	client.WithToken(rawToken).Get(fmt.Sprintf("/api/v1/projects/%d/upstreams", createdProj.Data.ID)).AssertOK()

	// Poll audit logs + cryptographic chain status via GET /api/v1/audit-logs
	auditResp := client.WithToken(rawToken).Get("/api/v1/audit-logs").AssertOK()
	var auditPayload struct {
		Chain actions.AuditChainReport `json:"chain"`
		Data  []models.AuditLog        `json:"data"`
	}
	if err := json.Unmarshal([]byte(auditResp.Body), &auditPayload); err != nil || !auditPayload.Chain.Valid || len(auditPayload.Data) < 3 {
		t.Fatalf("expected valid audit chain & entries, got %s", auditResp.Body)
	}

	// Verify Settings & Project detail pages render with new Wave 4 props
	client.ActingAs(&ownerA).Get("/settings").AssertOK().AssertInertia("Settings/Index")
	client.ActingAs(&ownerA).Get(fmt.Sprintf("/projects/%d", createdProj.Data.ID)).AssertOK().AssertInertia("Projects/Show")

	// Revoke token via Control Plane -> subsequent API v1 call immediately returns 401
	client.ActingAs(&ownerA).
		Delete(fmt.Sprintf("/settings/tokens/%d", tokModel.ID)).
		AssertRedirect("/settings")

	client.WithToken(rawToken).Get("/api/v1/projects").AssertUnauthorized()

	// Verify read-only token cannot mutate projects (403 insufficient_scope)
	_, readOnlyRaw, err := actions.CreateOrganizationToken(
		client.Context(),
		orgA.ID,
		ownerA.ID,
		"Read-Only Auditor",
		[]string{"projects:read", "audit:read"},
		nil,
		"127.0.0.1",
		config.From(client.Context()).App.Key,
	)
	if err != nil {
		t.Fatal(err)
	}
	client.WithToken(readOnlyRaw).Get("/api/v1/projects").AssertOK()
	client.WithToken(readOnlyRaw).
		PostJSON("/api/v1/projects", map[string]any{
			"name":              "Blocked API",
			"environment":       "production",
			"upstream_base_url": "https://blocked.example.com",
		}).
		AssertForbidden()

	// Verify read-only token model exists cleanly
	count, _ := model.Query[models.OrganizationToken]().Where("organization_id", "=", orgA.ID).Count(client.Context())
	if count < 3 {
		t.Fatalf("expected >=3 org tokens created, got %d", count)
	}
}
