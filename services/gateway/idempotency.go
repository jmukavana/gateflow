package gateway

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	idempotencyInFlightTTL  = 60 * time.Second
	idempotencyCompletedTTL = 24 * time.Hour
	maxIdempotentRespBytes  = 1 << 20 // 1 MiB
)

type IdempotencyState string

const (
	IdemStateInProgress IdempotencyState = "in_progress"
	IdemStateCompleted  IdempotencyState = "completed"
)

type IdempotencyRecord struct {
	State       IdempotencyState  `json:"state"`
	RequestHash string            `json:"request_hash"`
	StatusCode  int               `json:"status_code,omitempty"`
	ContentType string            `json:"content_type,omitempty"`
	Headers     map[string]string `json:"headers,omitempty"`
	Body        []byte            `json:"body,omitempty"`
}

// IdempotencyOutcome describes the result of acquiring an idempotency slot.
type IdempotencyOutcome int

const (
	IdemProceed IdempotencyOutcome = iota
	IdemReplay
	IdemConflictMismatch
	IdemConflictInProgress
)

type IdempotencyStore struct {
	Client *redis.Client
}

func NewIdempotencyStore(client *redis.Client) *IdempotencyStore {
	return &IdempotencyStore{Client: client}
}

func HashIdempotentRequest(method, relPath, rawQuery string, body []byte) string {
	h := sha256.New()
	h.Write([]byte(method))
	h.Write([]byte{'\n'})
	h.Write([]byte(relPath))
	h.Write([]byte{'\n'})
	h.Write([]byte(rawQuery))
	h.Write([]byte{'\n'})
	h.Write(body)
	return hex.EncodeToString(h.Sum(nil))
}

func IsMutatingMethod(method string) bool {
	switch method {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	default:
		return false
	}
}

func (s *IdempotencyStore) redisKey(apiKeyID int64, idemKey string) string {
	return fmt.Sprintf("gf:idem:%d:%s", apiKeyID, idemKey)
}

// Acquire atomically claims an idempotency key or returns a cached response / conflict.
func (s *IdempotencyStore) Acquire(ctx context.Context, apiKeyID int64, idemKey, reqHash string) (IdempotencyOutcome, *IdempotencyRecord, error) {
	if s == nil || s.Client == nil || idemKey == "" {
		return IdemProceed, nil, nil
	}

	key := s.redisKey(apiKeyID, idemKey)
	placeholder, err := json.Marshal(IdempotencyRecord{
		State:       IdemStateInProgress,
		RequestHash: reqHash,
	})
	if err != nil {
		return IdemProceed, nil, err
	}

	acquired, err := s.Client.SetNX(ctx, key, placeholder, idempotencyInFlightTTL).Result()
	if err != nil {
		// Fail open on Redis connectivity errors so idempotency store never blocks traffic.
		return IdemProceed, nil, nil
	}
	if acquired {
		return IdemProceed, nil, nil
	}

	raw, err := s.Client.Get(ctx, key).Bytes()
	if err != nil {
		return IdemProceed, nil, nil
	}

	var rec IdempotencyRecord
	if err := json.Unmarshal(raw, &rec); err != nil {
		return IdemProceed, nil, nil
	}
	if rec.RequestHash != reqHash {
		return IdemConflictMismatch, nil, nil
	}
	if rec.State == IdemStateInProgress {
		return IdemConflictInProgress, nil, nil
	}
	return IdemReplay, &rec, nil
}

// Complete stores the final response so future retries with the same Idempotency-Key
// receive the exact original payload without re-executing the upstream mutation.
func (s *IdempotencyStore) Complete(ctx context.Context, apiKeyID int64, idemKey, reqHash string, statusCode int, contentType string, headers map[string]string, body []byte) {
	if s == nil || s.Client == nil || idemKey == "" {
		return
	}
	if len(body) > maxIdempotentRespBytes {
		s.Release(ctx, apiKeyID, idemKey)
		return
	}
	rec := IdempotencyRecord{
		State:       IdemStateCompleted,
		RequestHash: reqHash,
		StatusCode:  statusCode,
		ContentType: contentType,
		Headers:     headers,
		Body:        body,
	}
	if encoded, err := json.Marshal(rec); err == nil {
		_ = s.Client.Set(ctx, s.redisKey(apiKeyID, idemKey), encoded, idempotencyCompletedTTL).Err()
	}
}

// Release frees an in-progress idempotency key after a retryable 5xx or network error.
func (s *IdempotencyStore) Release(ctx context.Context, apiKeyID int64, idemKey string) {
	if s == nil || s.Client == nil || idemKey == "" {
		return
	}
	_ = s.Client.Del(ctx, s.redisKey(apiKeyID, idemKey)).Err()
}
