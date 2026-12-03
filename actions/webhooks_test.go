package actions_test

import (
	"testing"
	"time"

	"app/actions"
)

func TestWebhookSignatureAndReplayProtection(t *testing.T) {
	secret := "whsec_super_secret_key"
	payload := []byte(`{"event_type":"quota.threshold_reached","threshold":80}`)
	now := time.Unix(1700000000, 0)

	sigHeader := actions.SignWebhookPayload(secret, now.Unix(), payload)

	if !actions.VerifyWebhookSignature(secret, sigHeader, payload, now.Add(2*time.Minute), 5*time.Minute) {
		t.Fatal("expected valid signature within tolerance")
	}
	if actions.VerifyWebhookSignature(secret, sigHeader, payload, now.Add(10*time.Minute), 5*time.Minute) {
		t.Fatal("expected expired timestamp to fail replay protection")
	}
	if actions.VerifyWebhookSignature("wrong_secret", sigHeader, payload, now, 5*time.Minute) {
		t.Fatal("expected wrong secret to fail verification")
	}
}
