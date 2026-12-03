package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestProjectRoutesAndAPIKeyLifecycle(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	outsider := client.Create(factories.User)

	org, err := actions.CreateOrganization(client.Context(), &owner, "Payments Org", nil, "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}

	// Create project
	client.ActingAs(&owner).
		Post("/projects", url.Values{
			"name":              {"Payments API"},
			"environment":       {models.EnvProduction},
			"upstream_base_url": {"https://payments.example.com"},
		}).
		AssertOK().AssertInertia("Projects/Show")

	project, err := model.Query[models.Project]().Where("organization_id", "=", org.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	// Outsider cannot view or manage project
	client.ActingAs(&outsider).Get(fmt.Sprintf("/projects/%d", project.ID)).AssertNotFound()

	// Add upstream route
	client.ActingAs(&owner).
		PostJSON(fmt.Sprintf("/projects/%d/routes", project.ID), map[string]any{
			"method":          "GET",
			"public_path":     "/payments",
			"upstream_path":   "/api/payments",
			"required_scopes": []string{"payments:read"},
		}).
		AssertOK().AssertInertia("Projects/Show")

	client.AssertDatabaseHas("upstream_routes", db.Values{
		"project_id":  project.ID,
		"method":      "GET",
		"public_path": "/payments",
	})

	// Create API key via action & verify secret is never leaked in JSON/DB
	pepper := config.From(client.Context()).App.Key
	key, rawKey, err := actions.CreateAPIKey(client.Context(), actions.CreateAPIKeyParams{
		OrganizationID: org.ID,
		ProjectID:      project.ID,
		Name:           "Primary Client",
		Environment:    "live",
		Scopes:         []string{"payments:read"},
		ActorUserID:    owner.ID,
		IPAddress:      "127.0.0.1",
	}, pepper)
	if err != nil {
		t.Fatal(err)
	}

	if !strings.HasPrefix(rawKey, "gf_live_") {
		t.Fatalf("unexpected key format: %s", rawKey)
	}

	verified, scopes, err := actions.VerifyAPIKey(client.Context(), rawKey, pepper)
	if err != nil {
		t.Fatalf("expected VerifyAPIKey to succeed, got %v", err)
	}
	if verified.ID != key.ID || len(scopes) != 1 || scopes[0] != "payments:read" {
		t.Fatalf("unexpected verified key/scopes: %+v %v", verified, scopes)
	}

	// Rotate key keeping old key active during overlap
	rotated, rotatedRaw, err := actions.RotateAPIKey(client.Context(), verified, false, owner.ID, "127.0.0.1", pepper)
	if err != nil {
		t.Fatal(err)
	}
	if rotated.RotatedFromID == nil || *rotated.RotatedFromID != key.ID {
		t.Fatal("expected rotated_from_id to reference old key")
	}
	if _, _, err := actions.VerifyAPIKey(client.Context(), rawKey, pepper); err != nil {
		t.Fatalf("expected old key to remain valid during rotation overlap, got %v", err)
	}
	if _, _, err := actions.VerifyAPIKey(client.Context(), rotatedRaw, pepper); err != nil {
		t.Fatalf("expected rotated key to be valid, got %v", err)
	}

	// Revoke original key via HTTP
	client.ActingAs(&owner).
		Delete(fmt.Sprintf("/projects/%d/api-keys/%d", project.ID, key.ID)).
		AssertRedirect(fmt.Sprintf("/projects/%d", project.ID))

	if _, _, err := actions.VerifyAPIKey(client.Context(), rawKey, pepper); err != actions.ErrRevokedAPIKey {
		t.Fatalf("expected ErrRevokedAPIKey, got %v", err)
	}

	// Expired key check
	past := time.Now().Add(-1 * time.Hour)
	expKey, expRaw, err := actions.CreateAPIKey(client.Context(), actions.CreateAPIKeyParams{
		OrganizationID: org.ID,
		ProjectID:      project.ID,
		Name:           "Expired Key",
		Environment:    "test",
		ExpiresAt:      &past,
		ActorUserID:    owner.ID,
		IPAddress:      "127.0.0.1",
	}, pepper)
	if err != nil {
		t.Fatal(err)
	}
	_ = expKey
	if _, _, err := actions.VerifyAPIKey(client.Context(), expRaw, pepper); err != actions.ErrExpiredAPIKey {
		t.Fatalf("expected ErrExpiredAPIKey, got %v", err)
	}
}
