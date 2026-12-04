package feature_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/services"
	"app/support/tenant"
	"app/tests"
)

func TestAPIKeyIPAllowlistAndMultiPepperRotation(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer upstream.Close()

	client := tests.New(t)
	svcs := services.From(client.Context())
	svcs.Gateway.AllowLoopback = true
	svcs.Gateway.Config.ClearLocal()

	owner := client.Create(factories.User)
	org, _ := actions.CreateOrganization(client.Context(), &owner, "IP Org", nil, "127.0.0.1")
	project, _ := actions.CreateProject(client.Context(), org.ID, owner.ID, "IP API", models.EnvProduction, upstream.URL, nil, 5000, 0, "127.0.0.1")
	_ = model.Create(client.Context(), &models.UpstreamRoute{
		UUID:         uuid.New(),
		ProjectID:    project.ID,
		Method:       "GET",
		PublicPath:   "/ping",
		UpstreamPath: "/ping",
		IsEnabled:    true,
	})

	pepper := config.From(client.Context()).App.Key

	// 1. Key restricted to 203.0.113.0/24 must reject loopback test client with 403 ip_not_allowed
	_, blockedKey, err := actions.CreateAPIKey(client.Context(), actions.CreateAPIKeyParams{
		OrganizationID: org.ID,
		ProjectID:      project.ID,
		Name:           "Corp Office Key",
		Environment:    "live",
		AllowedCIDRs:   []string{"203.0.113.0/24"},
		ActorUserID:    owner.ID,
	}, pepper)
	if err != nil {
		t.Fatal(err)
	}
	resp := client.WithToken(blockedKey).Get(fmt.Sprintf("/api/gw/%s/ping", project.Slug)).AssertForbidden()
	if !strings.Contains(resp.Body, "ip_not_allowed") {
		t.Fatalf("expected ip_not_allowed error, got %s", resp.Body)
	}

	// 2. Key allowing httptest default client IP (192.0.2.1) & loopback succeeds and preserves AllowedCIDRs on rotation
	allowedKeyModel, allowedKey, err := actions.CreateAPIKey(client.Context(), actions.CreateAPIKeyParams{
		OrganizationID: org.ID,
		ProjectID:      project.ID,
		Name:           "Allowed CIDR Key",
		Environment:    "live",
		AllowedCIDRs:   []string{"192.0.2.0/24", "127.0.0.1", "::1"},
		ActorUserID:    owner.ID,
	}, pepper)
	if err != nil {
		t.Fatal(err)
	}
	client.WithToken(allowedKey).Get(fmt.Sprintf("/api/gw/%s/ping", project.Slug)).AssertOK()

	rotatedModel, rotatedRaw, err := actions.RotateAPIKey(client.Context(), &allowedKeyModel, false, owner.ID, "127.0.0.1", pepper)
	if err != nil {
		t.Fatal(err)
	}
	if rotatedModel.AllowedCIDRs == nil || !strings.Contains(*rotatedModel.AllowedCIDRs, "192.0.2.0/24") {
		t.Fatalf("expected AllowedCIDRs preserved on rotation, got %v", rotatedModel.AllowedCIDRs)
	}
	client.WithToken(rotatedRaw).Get(fmt.Sprintf("/api/gw/%s/ping", project.Slug)).AssertOK()

	// 3. Zero-downtime pepper rotation: key hashed with old pepper still verifies via LegacyPeppers
	oldPepper := "legacy-pepper-v0-secret"
	_, legacyKey, err := actions.CreateAPIKey(client.Context(), actions.CreateAPIKeyParams{
		OrganizationID: org.ID,
		ProjectID:      project.ID,
		Name:           "Legacy Pepper Key",
		Environment:    "live",
		ActorUserID:    owner.ID,
	}, oldPepper)
	if err != nil {
		t.Fatal(err)
	}

	// Fails without legacy pepper configured
	client.WithToken(legacyKey).Get(fmt.Sprintf("/api/gw/%s/ping", project.Slug)).AssertUnauthorized()

	// Succeeds once legacy pepper is added
	svcs.Gateway.LegacyPeppers = []string{oldPepper}
	t.Cleanup(func() { svcs.Gateway.LegacyPeppers = nil })
	client.WithToken(legacyKey).Get(fmt.Sprintf("/api/gw/%s/ping", project.Slug)).AssertOK()
}

func TestWeightedMultiUpstreamLoadBalancingAndFailover(t *testing.T) {
	var hitsPrimary atomic.Int32
	var hitsCanary atomic.Int32
	var primaryFail atomic.Bool

	primarySrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hitsPrimary.Add(1)
		if primaryFail.Load() {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"target":"primary"}`))
	}))
	defer primarySrv.Close()

	canarySrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hitsCanary.Add(1)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"target":"canary"}`))
	}))
	defer canarySrv.Close()

	client := tests.New(t)
	svcs := services.From(client.Context())
	svcs.Gateway.AllowLoopback = true
	if err := svcs.Redis.Ping(client.Context()).Err(); err == nil {
		_ = svcs.Redis.FlushDB(client.Context()).Err()
		t.Cleanup(func() {
			_ = svcs.Redis.FlushDB(context.Background()).Err()
			svcs.Gateway.Config.ClearLocal()
		})
	}
	svcs.Gateway.Config.ClearLocal()

	owner := client.Create(factories.User)
	org, _ := actions.CreateOrganization(client.Context(), &owner, "LB Org", nil, "127.0.0.1")
	project, _ := actions.CreateProject(client.Context(), org.ID, owner.ID, "LB API", models.EnvProduction, primarySrv.URL, nil, 5000, 0, "127.0.0.1")
	_ = model.Create(client.Context(), &models.UpstreamRoute{
		UUID:         uuid.New(),
		ProjectID:    project.ID,
		Method:       "GET",
		PublicPath:   "/items",
		UpstreamPath: "/items",
		IsEnabled:    true,
	})

	// Add weighted upstreams via Control Plane handler (weight 3 primary : 1 canary)
	client.ActingAs(&owner).
		PostJSON(fmt.Sprintf("/projects/%d/upstreams", project.ID), map[string]any{
			"name":   "Primary v1",
			"url":    primarySrv.URL,
			"weight": 3,
		}).
		AssertRedirect(fmt.Sprintf("/projects/%d", project.ID))

	client.ActingAs(&owner).
		PostJSON(fmt.Sprintf("/projects/%d/upstreams", project.ID), map[string]any{
			"name":   "Canary v2",
			"url":    canarySrv.URL,
			"weight": 1,
		}).
		AssertRedirect(fmt.Sprintf("/projects/%d", project.ID))

	highRPM := 500
	_, rawKey, _ := actions.CreateAPIKey(client.Context(), actions.CreateAPIKeyParams{
		OrganizationID: org.ID,
		ProjectID:      project.ID,
		Name:           "LB Key",
		Environment:    "live",
		RateLimitRPM:   &highRPM,
		ActorUserID:    owner.ID,
	}, config.From(client.Context()).App.Key)

	// Send 8 requests -> expect 6 to primary, 2 to canary
	for range 8 {
		client.WithToken(rawKey).Get(fmt.Sprintf("/api/gw/%s/items", project.Slug)).AssertOK()
	}
	if hitsPrimary.Load() != 6 || hitsCanary.Load() != 2 {
		t.Fatalf("expected 6 primary / 2 canary hits, got primary=%d canary=%d", hitsPrimary.Load(), hitsCanary.Load())
	}

	// Trip primary's circuit breaker -> traffic must automatically route 100% to healthy canary
	primaryURL, _ := url.Parse(primarySrv.URL)
	for range 5 {
		svcs.Gateway.Breaker.RecordFailure(primaryURL.Host)
	}
	beforeCanary := hitsCanary.Load()
	for range 4 {
		r := client.WithToken(rawKey).Get(fmt.Sprintf("/api/gw/%s/items", project.Slug)).AssertOK()
		if !strings.Contains(r.Body, `"canary"`) {
			t.Fatalf("expected automatic failover to canary, got %s", r.Body)
		}
	}
	if hitsCanary.Load() != beforeCanary+4 {
		t.Fatalf("expected 4 failover hits on canary, got %d", hitsCanary.Load()-beforeCanary)
	}
}

func TestTamperEvidentAuditChainSIEMExportAndPruneJob(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	viewer := client.Create(factories.User)

	org, _ := actions.CreateOrganization(client.Context(), &owner, "SOC2 Org", nil, "127.0.0.1")
	_ = model.Create(client.Context(), &models.OrganizationMember{
		OrganizationID: org.ID,
		UserID:         viewer.ID,
		Role:           models.RoleViewer,
	})

	project, _ := actions.CreateProject(client.Context(), org.ID, owner.ID, "Audit API", models.EnvProduction, "https://example.com", nil, 5000, 0, "127.0.0.1")
	_, _, _ = actions.CreateAPIKey(client.Context(), actions.CreateAPIKeyParams{
		OrganizationID: org.ID,
		ProjectID:      project.ID,
		Name:           "Audit Key",
		Environment:    "live",
		ActorUserID:    owner.ID,
	}, config.From(client.Context()).App.Key)

	// 1. Verify unbroken hash chain
	report, err := actions.VerifyAuditLogChain(client.Context(), org.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !report.Valid || report.Checked < 2 {
		t.Fatalf("expected valid audit chain with >=2 entries, got %+v", report)
	}

	// 2. Viewer is forbidden from SIEM export; owner receives NDJSON + valid chain headers
	client.ActingAs(&viewer).Get("/settings/audit-logs/export").AssertForbidden()

	exportResp := client.ActingAs(&owner).Get("/settings/audit-logs/export").AssertOK()
	if exportResp.Header.Get("X-Audit-Chain-Valid") != "true" {
		t.Fatalf("expected X-Audit-Chain-Valid=true, got %q", exportResp.Header.Get("X-Audit-Chain-Valid"))
	}
	lines := strings.Split(strings.TrimSpace(exportResp.Body), "\n")
	if len(lines) < 2 {
		t.Fatalf("expected >=2 NDJSON lines, got %d", len(lines))
	}
	var first models.AuditLog
	if err := json.Unmarshal([]byte(lines[0]), &first); err != nil || first.EntryHash == nil || *first.EntryHash == "" {
		t.Fatalf("expected valid NDJSON audit log with entry_hash, got %q", lines[0])
	}

	// 3. Simulate tampering in DB -> VerifyAuditLogChain must catch it immediately
	if _, err := db.Exec(client.Context(), `UPDATE audit_logs SET action = 'tampered.action' WHERE id = ?`, first.ID); err != nil {
		t.Fatal(err)
	}
	tamperedReport, err := actions.VerifyAuditLogChain(client.Context(), org.ID)
	if err != nil {
		t.Fatal(err)
	}
	if tamperedReport.Valid || tamperedReport.BrokenLogID != first.ID {
		t.Fatalf("expected tamper detection on log ID %d, got %+v", first.ID, tamperedReport)
	}

	// 4. Test PruneOldAnalytics deletes old events while keeping recent events
	oldEventID := uuid.New()
	newEventID := uuid.New()
	keyModel, _ := model.Query[models.APIKey]().Where("organization_id", "=", org.ID).First(client.Context())

	_, _ = db.Exec(client.Context(), `
		INSERT INTO request_events (event_id, request_id, organization_id, project_id, api_key_id, method, matched_route, status_code, upstream_status, latency_ms, response_bytes, environment, occurred_at)
		VALUES (?, 'old-req', ?, ?, ?, 'GET', '/old', 200, 200, 10, 10, 'production', ?),
		       (?, 'new-req', ?, ?, ?, 'GET', '/new', 200, 200, 10, 10, 'production', ?)
	`,
		oldEventID, org.ID, project.ID, keyModel.ID, time.Now().UTC().Add(-120*24*time.Hour),
		newEventID, org.ID, project.ID, keyModel.ID, time.Now().UTC().Add(-24*time.Hour),
	)

	client.Attempt(jobs.PruneOldAnalytics{RetentionDays: 90, BatchSize: 500}).AssertSucceeded()

	client.AssertDatabaseMissing("request_events", db.Values{"event_id": oldEventID})
	client.AssertDatabaseHas("request_events", db.Values{"event_id": newEventID})

	// 5. Verify tenant.WithOrgRLS executes scoped transaction cleanly
	var orgCount int64
	if err := tenant.WithOrgRLS(client.Context(), org.ID, func(ctx context.Context) error {
		row, err := db.SelectOne[struct {
			Cnt int64 `db:"cnt"`
		}](ctx, `SELECT COUNT(*) AS cnt FROM projects WHERE organization_id = current_setting('app.current_org_id', true)::bigint`)
		if err != nil {
			return err
		}
		orgCount = row.Cnt
		return nil
	}); err != nil {
		t.Fatalf("WithOrgRLS failed: %v", err)
	}
	if orgCount != 1 {
		t.Fatalf("expected 1 project scoped via app.current_org_id, got %d", orgCount)
	}
}
