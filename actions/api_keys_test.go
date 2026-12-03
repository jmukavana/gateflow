package actions_test

import (
	"strings"
	"testing"

	"app/actions"
)

func TestAPIKeyGenerationAndVerification(t *testing.T) {
	pepper := "test-app-pepper"
	gen, err := actions.GenerateAPIKey("live", pepper)
	if err != nil {
		t.Fatal(err)
	}

	if !strings.HasPrefix(gen.FullKey, "gf_live_") {
		t.Fatalf("expected gf_live_ prefix, got %q", gen.FullKey)
	}

	prefix, secret, ok := actions.ParseAPIKey(gen.FullKey)
	if !ok {
		t.Fatalf("expected valid key parse for %q", gen.FullKey)
	}
	if prefix != gen.Prefix {
		t.Fatalf("prefix mismatch: got %q want %q", prefix, gen.Prefix)
	}
	if !actions.VerifySecretHash(secret, gen.SecretHash, pepper) {
		t.Fatal("expected secret hash verification to succeed")
	}
	if actions.VerifySecretHash(secret+"tamper", gen.SecretHash, pepper) {
		t.Fatal("expected tampered secret verification to fail")
	}
	if actions.VerifySecretHash(secret, gen.SecretHash, "wrong-pepper") {
		t.Fatal("expected wrong pepper verification to fail")
	}
}

func TestHasRequiredScopes(t *testing.T) {
	if !actions.HasRequiredScopes([]string{"payments:read", "users:read"}, []string{"payments:read"}) {
		t.Fatal("expected exact scope match")
	}
	if actions.HasRequiredScopes([]string{"payments:read"}, []string{"payments:write"}) {
		t.Fatal("expected missing scope to be rejected")
	}
	if !actions.HasRequiredScopes([]string{"payments:*"}, []string{"payments:read", "payments:write"}) {
		t.Fatal("expected namespace wildcard to match")
	}
	if !actions.HasRequiredScopes([]string{"*"}, []string{"reports:read"}) {
		t.Fatal("expected global wildcard to match")
	}
}
