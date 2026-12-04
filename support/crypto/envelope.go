package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"strings"
)

const envelopePrefixV1 = "enc:v1:"

// deriveKey deterministically derives a 32-byte AES-256 key from arbitrary key material.
func deriveKey(keyMaterial string) []byte {
	sum := sha256.Sum256([]byte("gateflow:envelope:v1:" + keyMaterial))
	return sum[:]
}

// Encrypt seals plaintext using AES-256-GCM with a fresh 96-bit random nonce and returns
// a versioned envelope string ("enc:v1:<base64url(nonce||ciphertext)>").
func Encrypt(plaintext, keyMaterial string) (string, error) {
	if keyMaterial == "" {
		return "", errors.New("encryption key material is empty")
	}
	block, err := aes.NewCipher(deriveKey(keyMaterial))
	if err != nil {
		return "", fmt.Errorf("create aes cipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("create gcm: %w", err)
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", fmt.Errorf("generate nonce: %w", err)
	}
	sealed := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return envelopePrefixV1 + base64.RawURLEncoding.EncodeToString(sealed), nil
}

// Decrypt opens a versioned AES-256-GCM envelope. For backward compatibility during
// rolling upgrades, values without the "enc:v1:" prefix are returned as-is.
func Decrypt(stored, keyMaterial string) (string, error) {
	if !strings.HasPrefix(stored, envelopePrefixV1) {
		return stored, nil
	}
	if keyMaterial == "" {
		return "", errors.New("decryption key material is empty")
	}
	raw, err := base64.RawURLEncoding.DecodeString(strings.TrimPrefix(stored, envelopePrefixV1))
	if err != nil {
		return "", fmt.Errorf("decode envelope: %w", err)
	}
	block, err := aes.NewCipher(deriveKey(keyMaterial))
	if err != nil {
		return "", fmt.Errorf("create aes cipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("create gcm: %w", err)
	}
	if len(raw) < gcm.NonceSize() {
		return "", errors.New("ciphertext shorter than nonce")
	}
	nonce, ciphertext := raw[:gcm.NonceSize()], raw[gcm.NonceSize():]
	plain, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", fmt.Errorf("decrypt envelope: %w", err)
	}
	return string(plain), nil
}

// IsEncrypted reports whether stored carries a versioned envelope prefix.
func IsEncrypted(stored string) bool {
	return strings.HasPrefix(stored, envelopePrefixV1)
}
