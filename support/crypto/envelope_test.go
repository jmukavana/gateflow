package crypto_test

import (
	"testing"

	appcrypto "app/support/crypto"
)

func TestEnvelopeEncryptDecryptRoundTripAndLegacyFallback(t *testing.T) {
	key := "base64:gateflow-test-key-material-32-bytes"
	secret := "whsec_0123456789abcdef0123456789abcdef"

	c1, err := appcrypto.Encrypt(secret, key)
	if err != nil {
		t.Fatalf("encrypt failed: %v", err)
	}
	c2, err := appcrypto.Encrypt(secret, key)
	if err != nil {
		t.Fatalf("second encrypt failed: %v", err)
	}
	if c1 == c2 {
		t.Fatalf("expected unique random nonces across encryptions")
	}
	if !appcrypto.IsEncrypted(c1) {
		t.Fatalf("expected enc:v1: prefix, got %q", c1)
	}

	plain, err := appcrypto.Decrypt(c1, key)
	if err != nil {
		t.Fatalf("decrypt failed: %v", err)
	}
	if plain != secret {
		t.Fatalf("expected %q, got %q", secret, plain)
	}

	if _, err := appcrypto.Decrypt(c1, "wrong-key"); err == nil {
		t.Fatalf("expected decryption with wrong key to fail")
	}

	// Legacy plaintext fallback for rolling upgrades
	legacy, err := appcrypto.Decrypt(secret, key)
	if err != nil || legacy != secret {
		t.Fatalf("expected legacy plaintext fallback to return %q, got %q (err=%v)", secret, legacy, err)
	}
}
