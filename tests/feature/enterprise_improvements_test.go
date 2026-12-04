package feature_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"go.laravel.com/config"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/actions"
	"app/database/factories"
	"app/jobs"
	"app/mails"
	"app/models"
	"app/services"
	"app/services/metrics"
	appcrypto "app/support/crypto"
	"app/tests"
)

func TestWebhookSecretsAreEncryptedAtRestAndDecryptForSigning(t *testing.T) {
	var gotSig string
	var gotBody []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotSig = r.Header.Get("X-GateFlow-Signature")
		gotBody, _ = io.ReadAll(r.Body)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	client := tests.New(t)
	owner := client.Create(factories.User)
	org, _ := actions.CreateOrganization(client.Context(), &owner, "Crypto Org", nil, "127.0.0.1")

	ep, rawSecret, err := actions.CreateWebhookEndpoint(client.Context(), org.ID, nil, srv.URL, nil, []string{"quota.threshold_reached"}, owner.ID, "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}

	if !appcrypto.IsEncrypted(ep.SecretEncrypted) {
		t.Fatalf("expected webhook secret to be stored with enc:v1: envelope, got %q", ep.SecretEncrypted)
	}
	if strings.Contains(ep.SecretEncrypted, rawSecret) {
		t.Fatalf("expected encrypted secret not to contain plaintext secret")
	}

	del := models.WebhookDelivery{
		UUID:              uuid.New(),
		WebhookEndpointID: ep.ID,
		EventID:           uuid.New(),
		EventType:         "quota.threshold_reached",
		Payload:           `{"event":"test"}`,
		Status:            "pending",
	}
	if err := model.Create(client.Context(), &del); err != nil {
		t.Fatal(err)
	}

	client.Attempt(jobs.DeliverWebhook{DeliveryID: del.ID, AllowLoopback: true}).AssertSucceeded()
	if !actions.VerifyWebhookSignature(rawSecret, gotSig, gotBody, time.Now(), 5*time.Minute) {
		t.Fatalf("expected valid webhook signature decrypted from AES-256-GCM envelope, got %q", gotSig)
	}

	// Verify rotation also re-encrypts
	newRaw, err := actions.RotateWebhookSecret(client.Context(), &ep, owner.ID, "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	if !appcrypto.IsEncrypted(ep.SecretEncrypted) || strings.Contains(ep.SecretEncrypted, newRaw) {
		t.Fatalf("expected rotated secret to be encrypted at rest")
	}
}

func TestOrgWideRateLimitSharesBucketAcrossAPIKeysAndEmitsIETFHeaders(t *testing.T) {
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
		svcs.Gateway.Config.ClearLocal()
	})

	owner := client.Create(factories.User)
	org, _ := actions.CreateOrganization(client.Context(), &owner, "Shared Bucket Org", nil, "127.0.0.1")
	project, _ := actions.CreateProject(client.Context(), org.ID, owner.ID, "Shared API", models.EnvProduction, upstream.URL, nil, 5000, 0, "127.0.0.1")
	_ = model.Create(client.Context(), &models.UpstreamRoute{
		UUID:         uuid.New(),
		ProjectID:    project.ID,
		Method:       "GET",
		PublicPath:   "/shared",
		UpstreamPath: "/shared",
		IsEnabled:    true,
	})

	// Org-wide rule (ProjectID=nil, APIKeyID=nil) with max 2 requests / 60s
	if err := model.Create(client.Context(), &models.RateLimitRule{
		UUID:           uuid.New(),
		OrganizationID: org.ID,
		Algorithm:      models.AlgoFixedWindow,
		MaxRequests:    2,
		WindowSeconds:  60,
		Priority:       10,
		IsEnabled:      true,
	}); err != nil {
		t.Fatal(err)
	}

	pepper := config.From(client.Context()).App.Key
	_, keyA, _ := actions.CreateAPIKey(client.Context(), actions.CreateAPIKeyParams{
		OrganizationID: org.ID,
		ProjectID:      project.ID,
		Name:           "Key A",
		Environment:    "live",
		ActorUserID:    owner.ID,
	}, pepper)
	_, keyB, _ := actions.CreateAPIKey(client.Context(), actions.CreateAPIKeyParams{
		OrganizationID: org.ID,
		ProjectID:      project.ID,
		Name:           "Key B",
		Environment:    "live",
		ActorUserID:    owner.ID,
	}, pepper)

	// Request 1 via Key A -> 200 (remaining 1) + IETF RateLimit headers
	r1 := client.WithToken(keyA).Get(fmt.Sprintf("/api/gw/%s/shared", project.Slug)).AssertOK()
	if !strings.Contains(r1.Header.Get("RateLimit-Policy"), "q=2;w=60") {
		t.Fatalf("expected IETF RateLimit-Policy header, got %q", r1.Header.Get("RateLimit-Policy"))
	}
	if !strings.Contains(r1.Header.Get("RateLimit"), "r=1;") {
		t.Fatalf("expected IETF RateLimit header with r=1, got %q", r1.Header.Get("RateLimit"))
	}

	// Request 2 via Key B -> 200 (remaining 0, sharing org bucket!)
	r2 := client.WithToken(keyB).Get(fmt.Sprintf("/api/gw/%s/shared", project.Slug)).AssertOK()
	if r2.Header.Get("X-RateLimit-Remaining") != "0" {
		t.Fatalf("expected shared org bucket remaining=0 on Key B, got %q", r2.Header.Get("X-RateLimit-Remaining"))
	}

	// Request 3 via Key A -> 429 Too Many Requests because org bucket is exhausted
	client.WithToken(keyA).Get(fmt.Sprintf("/api/gw/%s/shared", project.Slug)).AssertStatus(http.StatusTooManyRequests)
}

func TestGatewayIdempotencyReplayAndConflictDetection(t *testing.T) {
	var upstreamHits atomic.Int32
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := upstreamHits.Add(1)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = fmt.Fprintf(w, `{"charge_id":"ch_%d"}`, n)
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
		svcs.Gateway.Config.ClearLocal()
	})

	owner := client.Create(factories.User)
	org, _ := actions.CreateOrganization(client.Context(), &owner, "Idem Org", nil, "127.0.0.1")
	project, _ := actions.CreateProject(client.Context(), org.ID, owner.ID, "Idem API", models.EnvProduction, upstream.URL, nil, 5000, 0, "127.0.0.1")
	_ = model.Create(client.Context(), &models.UpstreamRoute{
		UUID:         uuid.New(),
		ProjectID:    project.ID,
		Method:       "POST",
		PublicPath:   "/charges",
		UpstreamPath: "/charges",
		IsEnabled:    true,
	})

	_, rawKey, _ := actions.CreateAPIKey(client.Context(), actions.CreateAPIKeyParams{
		OrganizationID: org.ID,
		ProjectID:      project.ID,
		Name:           "Idem Key",
		Environment:    "live",
		ActorUserID:    owner.ID,
	}, config.From(client.Context()).App.Key)

	// 1st POST executes upstream once
	resp1 := client.WithToken(rawKey).
		WithHeader("Idempotency-Key", "idem-order-99").
		PostJSON(fmt.Sprintf("/api/gw/%s/charges", project.Slug), map[string]any{"amount": 500}).
		AssertStatus(http.StatusCreated)

	if resp1.Header.Get("Idempotency-Replayed") != "" {
		t.Fatalf("first response should not be marked replayed")
	}
	if upstreamHits.Load() != 1 {
		t.Fatalf("expected 1 upstream hit, got %d", upstreamHits.Load())
	}

	// 2nd POST with same key + same body replays cached response without hitting upstream
	resp2 := client.WithToken(rawKey).
		WithHeader("Idempotency-Key", "idem-order-99").
		PostJSON(fmt.Sprintf("/api/gw/%s/charges", project.Slug), map[string]any{"amount": 500}).
		AssertStatus(http.StatusCreated)

	if resp2.Header.Get("Idempotency-Replayed") != "true" {
		t.Fatalf("expected Idempotency-Replayed: true on duplicate request")
	}
	if resp2.Body != resp1.Body {
		t.Fatalf("expected replayed body %q to match original %q", resp2.Body, resp1.Body)
	}
	if upstreamHits.Load() != 1 {
		t.Fatalf("expected upstream still hit only once, got %d", upstreamHits.Load())
	}

	// 3rd POST with same key + different payload -> 409 Conflict
	client.WithToken(rawKey).
		WithHeader("Idempotency-Key", "idem-order-99").
		PostJSON(fmt.Sprintf("/api/gw/%s/charges", project.Slug), map[string]any{"amount": 999}).
		AssertStatus(http.StatusConflict)
}

func TestGatewayEnforcesMaxConcurrencyFromPlan(t *testing.T) {
	started := make(chan struct{}, 2)
	release := make(chan struct{})
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started <- struct{}{}
		<-release
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"done":true}`))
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
		svcs.Gateway.Config.ClearLocal()
	})

	owner := client.Create(factories.User)
	org, _ := actions.CreateOrganization(client.Context(), &owner, "Conc Org", nil, "127.0.0.1")
	project, _ := actions.CreateProject(client.Context(), org.ID, owner.ID, "Conc API", models.EnvProduction, upstream.URL, nil, 5000, 0, "127.0.0.1")
	_ = model.Create(client.Context(), &models.UpstreamRoute{
		UUID:         uuid.New(),
		ProjectID:    project.ID,
		Method:       "GET",
		PublicPath:   "/work",
		UpstreamPath: "/work",
		IsEnabled:    true,
	})

	plan := models.Plan{
		UUID:              uuid.New(),
		Name:              "Strict Single Slot",
		Slug:              "strict-single-" + uuid.NewString()[:8],
		RequestsPerMinute: 100,
		MonthlyQuota:      1000,
		MaxConcurrency:    1,
		IsActive:          true,
	}
	if err := model.Create(client.Context(), &plan); err != nil {
		t.Fatal(err)
	}

	_, rawKey, err := actions.CreateAPIKey(client.Context(), actions.CreateAPIKeyParams{
		OrganizationID: org.ID,
		ProjectID:      project.ID,
		PlanID:         &plan.ID,
		Name:           "Conc Key",
		Environment:    "live",
		ActorUserID:    owner.ID,
	}, config.From(client.Context()).App.Key)
	if err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		client.WithToken(rawKey).Get(fmt.Sprintf("/api/gw/%s/work", project.Slug)).AssertOK()
	}()

	// Wait until request #1 is actively executing against upstream
	select {
	case <-started:
	case <-time.After(5 * time.Second):
		close(release)
		t.Fatal("timed out waiting for first request to reach upstream")
	}

	// Request #2 while #1 is in flight must be rejected with 429 concurrency_limit_exceeded
	r2 := client.WithToken(rawKey).Get(fmt.Sprintf("/api/gw/%s/work", project.Slug)).AssertStatus(http.StatusTooManyRequests)
	if !strings.Contains(r2.Body, "concurrency_limit_exceeded") {
		t.Fatalf("expected concurrency_limit_exceeded error, got %s", r2.Body)
	}

	// Unblock #1 and verify slot is freed for #3
	close(release)
	wg.Wait()

	client.WithToken(rawKey).Get(fmt.Sprintf("/api/gw/%s/work", project.Slug)).AssertOK()
}

func TestCircuitBreakerTripDispatchesUpstreamFailureAlertAndHistograms(t *testing.T) {
	failingUpstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"error":"boom"}`))
	}))
	defer failingUpstream.Close()

	client := tests.New(t)
	emails := mailtest.New(client)
	queued := queuetest.New(client)
	svcs := services.From(client.Context())
	svcs.Gateway.AllowLoopback = true
	svcs.Gateway.Config.ClearLocal()

	owner := client.Create(factories.User)
	billingEmail := "sre@gateflow.dev"
	org, _ := actions.CreateOrganization(client.Context(), &owner, "CB Org", &billingEmail, "127.0.0.1")
	project, _ := actions.CreateProject(client.Context(), org.ID, owner.ID, "Flaky API", models.EnvProduction, failingUpstream.URL, nil, 5000, 0, "127.0.0.1")
	_ = model.Create(client.Context(), &models.UpstreamRoute{
		UUID:         uuid.New(),
		ProjectID:    project.ID,
		Method:       "GET",
		PublicPath:   "/fail",
		UpstreamPath: "/fail",
		IsEnabled:    true,
	})

	rpm := 100
	_, rawKey, _ := actions.CreateAPIKey(client.Context(), actions.CreateAPIKeyParams{
		OrganizationID: org.ID,
		ProjectID:      project.ID,
		Name:           "CB Key",
		Environment:    "live",
		RateLimitRPM:   &rpm,
		ActorUserID:    owner.ID,
	}, config.From(client.Context()).App.Key)

	// 5 consecutive 500s open the circuit breaker and queue SendUpstreamFailureAlert
	for range 5 {
		client.WithToken(rawKey).Get(fmt.Sprintf("/api/gw/%s/fail", project.Slug)).AssertStatus(http.StatusInternalServerError)
	}
	// 6th call is short-circuited with 503 upstream_circuit_open
	r6 := client.WithToken(rawKey).Get(fmt.Sprintf("/api/gw/%s/fail", project.Slug)).AssertStatus(http.StatusServiceUnavailable)
	if !strings.Contains(r6.Body, "upstream_circuit_open") {
		t.Fatalf("expected upstream_circuit_open, got %s", r6.Body)
	}

	var alertJob jobs.SendUpstreamFailureAlert
	queued.AssertPushed(func(j queuetest.Job[jobs.SendUpstreamFailureAlert]) bool {
		alertJob = j.Job
		return j.Job.ProjectID == project.ID
	})

	client.Attempt(alertJob).AssertSucceeded()
	emails.AssertSent(func(m mails.UpstreamRepeatedFailures, em *mail.Email) bool {
		return m.ProjectName == "Flaky API" && em.HasTo(billingEmail)
	})

	// Verify Prometheus histogram buckets + protected /metrics token check
	prom := metrics.Default.RenderPrometheus()
	if !strings.Contains(prom, `gateflow_gateway_request_duration_seconds_bucket{le="0.05"}`) ||
		!strings.Contains(prom, `gateflow_gateway_request_duration_seconds_bucket{le="+Inf"}`) {
		t.Fatalf("expected Prometheus latency histogram buckets, got:\n%s", prom)
	}

	svcs.MetricsToken = "super-secret-scrape-token"
	t.Cleanup(func() { svcs.MetricsToken = "" })

	client.Get("/metrics").AssertUnauthorized()
	client.WithToken("wrong-token").Get("/metrics").AssertUnauthorized()
	client.WithToken("super-secret-scrape-token").Get("/metrics").AssertOK()
}

func TestLoginBruteForceThrottling(t *testing.T) {
	client := tests.New(t)
	svcs := services.From(client.Context())
	if err := svcs.Redis.Ping(client.Context()).Err(); err != nil {
		t.Skipf("redis unavailable: %v", err)
	}
	_ = svcs.Redis.FlushDB(client.Context()).Err()
	t.Cleanup(func() {
		_ = svcs.Redis.FlushDB(context.Background()).Err()
	})

	user := client.Create(factories.User)
	for range 10 {
		client.Post("/login", url.Values{
			"email":    {user.Email},
			"password": {"wrong-password-123"},
		})
	}

	// 11th attempt must be rate-limited with 429 Too Many Requests + Retry-After
	resp := client.Post("/login", url.Values{
		"email":    {user.Email},
		"password": {"wrong-password-123"},
	}).AssertStatus(http.StatusTooManyRequests)
	if resp.Header.Get("Retry-After") == "" {
		t.Fatalf("expected Retry-After header on throttled login")
	}
}
