package feature_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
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
	"app/tests"
)

func TestQuotaThresholdTriggersEmailAndSignedWebhookOnce(t *testing.T) {
	var receivedSig string
	var receivedBody []byte
	webhookSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedSig = r.Header.Get("X-GateFlow-Signature")
		receivedBody, _ = io.ReadAll(r.Body)
		w.WriteHeader(http.StatusOK)
	}))
	defer webhookSrv.Close()

	client := tests.New(t)
	emails := mailtest.New(client)
	queued := queuetest.New(client)

	owner := client.Create(factories.User)
	billingEmail := "alerts@example.com"
	org, _ := actions.CreateOrganization(client.Context(), &owner, "Alert Org", &billingEmail, "127.0.0.1")
	project, _ := actions.CreateProject(client.Context(), org.ID, owner.ID, "Alert API", models.EnvProduction, "https://example.com", nil, 5000, 0, "127.0.0.1")

	quotaLimit := int64(100)
	key, _, _ := actions.CreateAPIKey(client.Context(), actions.CreateAPIKeyParams{
		OrganizationID: org.ID,
		ProjectID:      project.ID,
		Name:           "Alert Key",
		Environment:    "live",
		MonthlyQuota:   &quotaLimit,
		ActorUserID:    owner.ID,
	}, config.From(client.Context()).App.Key)

	ep, rawSecret, err := actions.CreateWebhookEndpoint(client.Context(), org.ID, &project.ID, webhookSrv.URL, nil, []string{"quota.threshold_reached"}, owner.ID, "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}

	period := time.Now().UTC().Format("2006-01")
	_ = model.Create(client.Context(), &models.MonthlyQuota{
		UUID:           uuid.New(),
		OrganizationID: org.ID,
		APIKeyID:       key.ID,
		BillingPeriod:  period,
		QuotaLimit:     100,
		UsedCount:      79, // next request makes 80/100 = 80%
		OveragePolicy:  "block",
	})

	// 8th request -> crosses 80% threshold
	client.Attempt(jobs.RecordUsageEvent{
		EventID:        uuid.New(),
		RequestID:      "req-8",
		OrganizationID: org.ID,
		ProjectID:      project.ID,
		APIKeyID:       key.ID,
		Method:         "GET",
		MatchedRoute:   "/ping",
		StatusCode:     200,
		LatencyMS:      10,
		Environment:    models.EnvProduction,
		OccurredAt:     time.Now().UTC(),
	}).AssertSucceeded()

	emails.AssertSent(func(m mails.QuotaThresholdReached, email *mail.Email) bool {
		return m.ThresholdPercent == 80 && email.HasTo(billingEmail)
	})

	var deliveryID int64
	queued.AssertPushed(func(j queuetest.Job[jobs.DeliverWebhook]) bool {
		deliveryID = j.Job.DeliveryID
		return deliveryID > 0
	})

	// Execute webhook delivery with AllowLoopback=true for httptest.Server
	client.Attempt(jobs.DeliverWebhook{DeliveryID: deliveryID, AllowLoopback: true}).AssertSucceeded()

	if !actions.VerifyWebhookSignature(rawSecret, receivedSig, receivedBody, time.Now(), 5*time.Minute) {
		t.Fatalf("expected valid HMAC-SHA256 webhook signature, got %q", receivedSig)
	}

	del, _ := model.Find[models.WebhookDelivery](client.Context(), deliveryID)
	if del.Status != "delivered" || del.WebhookEndpointID != ep.ID {
		t.Fatalf("expected delivered webhook status, got %+v", del)
	}

	// 81st request (81%) -> still under 90%, must NOT send another 80% email
	client.Attempt(jobs.RecordUsageEvent{
		EventID:        uuid.New(),
		RequestID:      "req-9",
		OrganizationID: org.ID,
		ProjectID:      project.ID,
		APIKeyID:       key.ID,
		Method:         "GET",
		MatchedRoute:   "/ping",
		StatusCode:     200,
		LatencyMS:      10,
		Environment:    models.EnvProduction,
		OccurredAt:     time.Now().UTC(),
	}).AssertSucceeded()

	thresholdEmails := 0
	for _, em := range emails.Emails() {
		if strings.Contains(em.Subject, "80%") {
			thresholdEmails++
		}
	}
	if thresholdEmails != 1 {
		t.Fatalf("expected exactly 1 80%% threshold email alert, got %d", thresholdEmails)
	}
}
