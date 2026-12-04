package gateway

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"go.laravel.com/date"
	"go.laravel.com/web"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/propagation"

	"app/actions"
	"app/models"
	"app/services/metrics"
)

const maxRequestBodyBytes = 10 << 20 // 10 MiB

var errPayloadTooLarge = errors.New("request body exceeds maximum allowed size")

type RateLimitDecision struct {
	Allowed       bool
	Limit         int
	Remaining     int
	ResetUnix     int64
	RetryAfter    int
	WindowSeconds int
	PolicyName    string
}

type RateLimiter interface {
	Check(ctx context.Context, key *models.APIKey, project *models.Project, route *models.UpstreamRoute) (RateLimitDecision, error)
}

// SnapshotRateLimiter is an optional fast-path interface that avoids querying PostgreSQL
// by evaluating rules already loaded inside ProjectSnapshot.
type SnapshotRateLimiter interface {
	CheckWithSnapshot(ctx context.Context, key *models.APIKey, snap *ProjectSnapshot, route *models.UpstreamRoute) (RateLimitDecision, error)
}

type QuotaManager interface {
	Reserve(ctx context.Context, key *models.APIKey, project *models.Project) (remaining int64, allowed bool, err error)
}

// ReleasableQuotaManager is an optional extension allowing the gateway to refund a
// reserved monthly quota unit when an internal gateway error occurs before upstream execution.
type ReleasableQuotaManager interface {
	Release(ctx context.Context, key *models.APIKey, project *models.Project)
}

type ConcurrencyLimiter interface {
	Acquire(ctx context.Context, key *models.APIKey, project *models.Project, requestID string) (release func(), allowed bool, limit int, err error)
}

type UpstreamAlert struct {
	OrganizationID int64
	ProjectID      int64
	ProjectName    string
	UpstreamHost   string
	ErrorSummary   string
}

type UpstreamAlertPublisher interface {
	PublishCircuitOpened(ctx context.Context, alert UpstreamAlert)
}

type UsageEvent struct {
	EventID        uuid.UUID
	RequestID      string
	OrganizationID int64
	ProjectID      int64
	APIKeyID       int64
	ClientID       *int64
	Method         string
	MatchedRoute   string
	StatusCode     int
	UpstreamStatus int
	LatencyMS      int64
	ResponseBytes  int64
	ErrorCategory  string
	Environment    string
	OccurredAt     time.Time
}

type UsagePublisher interface {
	Publish(ctx context.Context, ev UsageEvent)
}

type Engine struct {
	Pepper        string
	LegacyPeppers []string
	AllowLoopback bool
	Breaker       *CircuitBreaker
	Keys          *KeyCache
	Config        *ConfigCache
	Limiter       RateLimiter
	Quotas        QuotaManager
	Concurrency   ConcurrencyLimiter
	Idempotency   *IdempotencyStore
	Publisher     UsagePublisher
	Alerts        UpstreamAlertPublisher

	clientOnce     sync.Once
	strictClient   *http.Client
	loopbackClient *http.Client
}

func NewEngine(pepper string, allowLoopback bool) *Engine {
	return &Engine{
		Pepper:        pepper,
		AllowLoopback: allowLoopback,
		Breaker:       NewCircuitBreaker(5, 30*time.Second),
	}
}

func (e *Engine) httpClient() *http.Client {
	e.clientOnce.Do(func() {
		e.strictClient = NewPooledSafeHTTPClient(false)
		e.loopbackClient = NewPooledSafeHTTPClient(true)
	})
	if e.AllowLoopback {
		return e.loopbackClient
	}
	return e.strictClient
}

type errorBody struct {
	Error struct {
		Code      string `json:"code"`
		Message   string `json:"message"`
		RequestID string `json:"request_id"`
	} `json:"error"`
}

func jsonError(status int, code, message, requestID string) *web.Response {
	var body errorBody
	body.Error.Code = code
	body.Error.Message = message
	body.Error.RequestID = requestID
	return web.JSON(body).WithStatus(status).WithHeader("X-Request-Id", requestID)
}

type maxBytesReader struct {
	rc        io.ReadCloser
	remaining int64
}

func (m *maxBytesReader) Read(p []byte) (int, error) {
	if m.remaining <= 0 {
		var probe [1]byte
		n, err := m.rc.Read(probe[:])
		if n > 0 {
			return 0, errPayloadTooLarge
		}
		if err != nil {
			return 0, err
		}
		return 0, io.EOF
	}
	if int64(len(p)) > m.remaining {
		p = p[:m.remaining]
	}
	n, err := m.rc.Read(p)
	m.remaining -= int64(n)
	return n, err
}

func (m *maxBytesReader) Close() error {
	return m.rc.Close()
}

func (e *Engine) Handle(r *web.Request) *web.Response {
	start := time.Now()
	metrics.Default.ActiveRequests.Add(1)
	defer metrics.Default.ActiveRequests.Add(-1)

	tracer := otel.Tracer("gateflow/gateway")
	ctx, span := tracer.Start(r, "gateway.handle")
	defer span.End()

	requestID := strings.TrimSpace(r.Header.Get("X-Request-Id"))
	if requestID == "" {
		requestID = uuid.NewString()
	}
	traceID := ""
	if sc := span.SpanContext(); sc.IsValid() {
		traceID = sc.TraceID().String()
	}
	span.SetAttributes(
		attribute.String("gateflow.request_id", requestID),
		attribute.String("http.request.method", r.Method),
	)

	attachTrace := func(resp *web.Response) *web.Response {
		if traceID != "" {
			resp = resp.WithHeader("X-Trace-Id", traceID)
		}
		return resp
	}

	rawKey := extractAPIKey(r.Request)
	if rawKey == "" {
		return attachTrace(jsonError(http.StatusUnauthorized, "missing_api_key", "API key is required.", requestID))
	}

	// 1. Authenticate API key (cached in Redis when KeyCache is configured)
	authCtx, authSpan := tracer.Start(ctx, "gateway.auth")
	var apiKey *models.APIKey
	var grantedScopes []string
	var err error
	if e.Keys != nil {
		apiKey, grantedScopes, err = e.Keys.Verify(authCtx, rawKey, e.Pepper, e.LegacyPeppers...)
	} else {
		apiKey, grantedScopes, err = actions.VerifyAPIKey(authCtx, rawKey, e.Pepper, e.LegacyPeppers...)
	}
	authSpan.End()
	if err != nil {
		return attachTrace(jsonError(http.StatusUnauthorized, "invalid_api_key", "The provided API key is invalid, expired, or revoked.", requestID))
	}

	// 1b. Enforce per-key IP/CIDR allowlist if configured
	if !actions.IsIPAllowed(apiKey.AllowedCIDRs, r.IP()) {
		metrics.Default.RecordRequest(http.StatusForbidden, time.Since(start).Milliseconds())
		return attachTrace(jsonError(http.StatusForbidden, "ip_not_allowed", "Client IP address is not authorized for this API key.", requestID))
	}

	// 2. Resolve project + routes + rules from L1/L2 ConfigCache (zero Postgres on hit)
	routeCtx, routeSpan := tracer.Start(ctx, "gateway.route_match")
	projectSlug := r.PathValue("project")
	var snap *ProjectSnapshot
	if e.Config != nil {
		snap, err = e.Config.GetProjectSnapshot(routeCtx, apiKey.OrganizationID, projectSlug)
	} else {
		snap, err = loadProjectSnapshotFromDB(routeCtx, apiKey.OrganizationID, projectSlug)
	}
	if err != nil {
		routeSpan.End()
		if IsNotFound(err) {
			return attachTrace(jsonError(http.StatusNotFound, "project_not_found", "Unknown or inactive project.", requestID))
		}
		return attachTrace(jsonError(http.StatusServiceUnavailable, "gateway_error", "Unable to resolve project.", requestID))
	}
	project := snap.Project
	if project.ID != apiKey.ProjectID {
		routeSpan.End()
		return attachTrace(jsonError(http.StatusForbidden, "project_mismatch", "API key is not authorized for this project.", requestID))
	}

	relPath := "/" + strings.TrimPrefix(r.PathValue("path"), "/")
	matched, ok := MatchRoute(snap.Routes, r.Method, relPath)
	routeSpan.End()
	if !ok {
		return attachTrace(jsonError(http.StatusNotFound, "route_not_found", "No matching route found for this method and path.", requestID))
	}
	span.SetAttributes(
		attribute.String("http.route", matched.Route.PublicPath),
		attribute.Int64("gateflow.project_id", project.ID),
		attribute.Int64("gateflow.organization_id", project.OrganizationID),
	)

	if !actions.HasRequiredScopes(grantedScopes, matched.RequiredScopes) {
		return attachTrace(jsonError(http.StatusForbidden, "insufficient_scope", "API key lacks required scope for this endpoint.", requestID))
	}

	// 3. Enforce rate limits (single-RTT atomic evaluation + IETF RateLimit headers)
	var rlHeaders map[string]string
	if e.Limiter != nil {
		rlCtx, rlSpan := tracer.Start(ctx, "gateway.rate_limit")
		var dec RateLimitDecision
		if snapLimiter, ok := e.Limiter.(SnapshotRateLimiter); ok {
			dec, err = snapLimiter.CheckWithSnapshot(rlCtx, apiKey, snap, &matched.Route)
		} else {
			dec, err = e.Limiter.Check(rlCtx, apiKey, &project, &matched.Route)
		}
		rlSpan.End()
		if err != nil {
			if !project.FailOpenOnRedisError {
				return attachTrace(jsonError(http.StatusServiceUnavailable, "rate_limiter_unavailable", "Rate limiter unavailable.", requestID))
			}
		} else {
			rlHeaders = buildRateLimitHeaders(dec)
			if !dec.Allowed {
				metrics.Default.RateLimitRejections.Add(1)
				metrics.Default.RecordRequest(http.StatusTooManyRequests, time.Since(start).Milliseconds())
				resp := jsonError(http.StatusTooManyRequests, "rate_limit_exceeded", "Rate limit exceeded.", requestID)
				for k, v := range rlHeaders {
					resp = resp.WithHeader(k, v)
				}
				if dec.RetryAfter > 0 {
					resp = resp.WithHeader("Retry-After", strconv.Itoa(dec.RetryAfter))
				}
				e.publishEvent(r, requestID, apiKey, &project, matched, http.StatusTooManyRequests, 0, start, 0, "rate_limit")
				return attachTrace(resp)
			}
		}
	}

	// 4. Enforce distributed concurrency limit (plans.max_concurrency)
	var releaseConcurrency func()
	if e.Concurrency != nil {
		concCtx, concSpan := tracer.Start(ctx, "gateway.concurrency")
		relFn, allowed, maxConc, err := e.Concurrency.Acquire(concCtx, apiKey, &project, requestID)
		concSpan.End()
		if err != nil {
			if !project.FailOpenOnRedisError {
				return attachTrace(jsonError(http.StatusServiceUnavailable, "concurrency_unavailable", "Concurrency limiter unavailable.", requestID))
			}
		} else if !allowed {
			metrics.Default.ConcurrencyRejections.Add(1)
			metrics.Default.RecordRequest(http.StatusTooManyRequests, time.Since(start).Milliseconds())
			resp := jsonError(http.StatusTooManyRequests, "concurrency_limit_exceeded", fmt.Sprintf("Maximum concurrent requests (%d) exceeded.", maxConc), requestID).
				WithHeader("Retry-After", "1")
			for k, v := range rlHeaders {
				resp = resp.WithHeader(k, v)
			}
			e.publishEvent(r, requestID, apiKey, &project, matched, http.StatusTooManyRequests, 0, start, 0, "concurrency_limit")
			return attachTrace(resp)
		} else {
			releaseConcurrency = relFn
			if releaseConcurrency != nil {
				defer releaseConcurrency()
			}
		}
	}

	// 5. Reserve monthly quota (rollback if internal gateway failure occurs pre-upstream)
	quotaReserved := false
	releaseQuota := func() {
		if !quotaReserved {
			return
		}
		quotaReserved = false
		if rel, ok := e.Quotas.(ReleasableQuotaManager); ok {
			rel.Release(context.WithoutCancel(r), apiKey, &project)
		}
	}
	if e.Quotas != nil {
		qCtx, qSpan := tracer.Start(ctx, "gateway.quota")
		_, allowed, err := e.Quotas.Reserve(qCtx, apiKey, &project)
		qSpan.End()
		if err != nil {
			if !project.FailOpenOnRedisError {
				return attachTrace(jsonError(http.StatusServiceUnavailable, "quota_unavailable", "Quota service unavailable.", requestID))
			}
		} else if !allowed {
			metrics.Default.QuotaRejections.Add(1)
			metrics.Default.RecordRequest(http.StatusTooManyRequests, time.Since(start).Milliseconds())
			e.publishEvent(r, requestID, apiKey, &project, matched, http.StatusTooManyRequests, 0, start, 0, "quota_exceeded")
			return attachTrace(jsonError(http.StatusTooManyRequests, "quota_exceeded", "Monthly request quota exhausted.", requestID))
		} else {
			quotaReserved = true
		}
	}

	selectedBaseURL := SelectUpstreamBaseURL(&project, snap.Upstreams, e.Breaker)
	targetURL, err := buildUpstreamURL(selectedBaseURL, matched.UpstreamPath, r.URL.RawQuery)
	if err != nil {
		releaseQuota()
		return attachTrace(jsonError(http.StatusBadGateway, "invalid_upstream", "Invalid upstream destination.", requestID))
	}
	span.SetAttributes(attribute.String("server.address", targetURL.Host))

	if !e.Breaker.Allow(targetURL.Host) {
		releaseQuota()
		e.publishEvent(r, requestID, apiKey, &project, matched, http.StatusServiceUnavailable, 0, start, 0, "circuit_open")
		return attachTrace(jsonError(http.StatusServiceUnavailable, "upstream_circuit_open", "Upstream service temporarily unavailable.", requestID))
	}

	attempts := 1
	if IsIdempotentRequest(r.Method, r.Header) && project.MaxRetries > 0 {
		attempts += min(project.MaxRetries, 3)
	}

	idemKey := strings.TrimSpace(r.Header.Get("Idempotency-Key"))
	useIdempotency := e.Idempotency != nil && idemKey != "" && IsMutatingMethod(r.Method)
	needBodyBuffer := attempts > 1 || useIdempotency

	if r.ContentLength > maxRequestBodyBytes {
		releaseQuota()
		return attachTrace(jsonError(http.StatusRequestEntityTooLarge, "payload_too_large", "Request body exceeds maximum allowed size.", requestID))
	}

	var bodyBytes []byte
	if needBodyBuffer && r.Body != nil {
		limited := io.LimitReader(r.Body, maxRequestBodyBytes+1)
		bodyBytes, err = io.ReadAll(limited)
		if err != nil {
			releaseQuota()
			return attachTrace(jsonError(http.StatusBadRequest, "invalid_body", "Failed to read request body.", requestID))
		}
		if len(bodyBytes) > maxRequestBodyBytes {
			releaseQuota()
			return attachTrace(jsonError(http.StatusRequestEntityTooLarge, "payload_too_large", "Request body exceeds maximum allowed size.", requestID))
		}
	}

	// 6. Check / claim Idempotency-Key for mutating requests
	var idemHash string
	if useIdempotency {
		idemHash = HashIdempotentRequest(r.Method, relPath, r.URL.RawQuery, bodyBytes)
		outcome, rec, _ := e.Idempotency.Acquire(ctx, apiKey.ID, idemKey, idemHash)
		switch outcome {
		case IdemConflictMismatch:
			releaseQuota()
			return attachTrace(jsonError(http.StatusConflict, "idempotency_key_mismatch", "Idempotency-Key was already used with a different request payload.", requestID))
		case IdemConflictInProgress:
			releaseQuota()
			return attachTrace(jsonError(http.StatusConflict, "idempotency_request_in_progress", "A request with this Idempotency-Key is currently in progress.", requestID).
				WithHeader("Retry-After", "1"))
		case IdemReplay:
			releaseQuota()
			metrics.Default.IdempotencyReplays.Add(1)
			metrics.Default.RecordRequest(rec.StatusCode, time.Since(start).Milliseconds())
			replayedBody := rec.Body
			resp := web.Stream(func(w io.Writer) error {
				_, err := w.Write(replayedBody)
				return err
			}).
				WithStatus(rec.StatusCode).
				WithHeader("Content-Type", rec.ContentType).
				WithHeader("X-Request-Id", requestID).
				WithHeader("Idempotency-Replayed", "true")
			for k, v := range rec.Headers {
				resp = resp.WithHeader(k, v)
			}
			for k, v := range rlHeaders {
				resp = resp.WithHeader(k, v)
			}
			e.publishEvent(r, requestID, apiKey, &project, matched, rec.StatusCode, rec.StatusCode, start, int64(len(rec.Body)), "idempotency_replay")
			return attachTrace(resp)
		}
	}

	timeout := time.Duration(project.TimeoutMS) * time.Millisecond
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	client := e.httpClient()

	// 7. Forward request using shared pooled HTTP/2 SSRF-safe client + per-attempt timeout
	var upResp *http.Response
	var upErr error
	var cancelAttempt context.CancelFunc

	upCtx, upSpan := tracer.Start(ctx, "gateway.upstream")
	for attempt := range attempts {
		if attempt > 0 {
			select {
			case <-r.Done():
				upSpan.End()
				if useIdempotency {
					e.Idempotency.Release(context.WithoutCancel(r), apiKey.ID, idemKey)
				}
				return attachTrace(jsonError(http.StatusGatewayTimeout, "client_canceled", "Client canceled request.", requestID))
			case <-time.After(RetryBackoff(attempt - 1)):
			}
		}

		attemptCtx, cancel := context.WithTimeout(upCtx, timeout)
		var bodyReader io.Reader
		if needBodyBuffer {
			if len(bodyBytes) > 0 {
				bodyReader = bytes.NewReader(bodyBytes)
			}
		} else if r.Body != nil {
			bodyReader = &maxBytesReader{rc: r.Body, remaining: maxRequestBodyBytes}
		}

		req, err := http.NewRequestWithContext(attemptCtx, r.Method, targetURL.String(), bodyReader)
		if err != nil {
			cancel()
			upSpan.End()
			releaseQuota()
			if useIdempotency {
				e.Idempotency.Release(context.WithoutCancel(r), apiKey.ID, idemKey)
			}
			return attachTrace(jsonError(http.StatusBadGateway, "upstream_request_error", "Failed to construct upstream request.", requestID))
		}
		if needBodyBuffer {
			req.ContentLength = int64(len(bodyBytes))
		} else if r.ContentLength >= 0 {
			req.ContentLength = r.ContentLength
		}

		copySafeHeaders(req.Header, r.Header)
		otel.GetTextMapPropagator().Inject(attemptCtx, propagation.HeaderCarrier(req.Header))
		req.Header.Set("X-Request-Id", requestID)
		if ip := r.IP(); ip != "" {
			req.Header.Set("X-Forwarded-For", ip)
		}

		upResp, upErr = client.Do(req)
		if upErr == nil && upResp.StatusCode < 500 {
			cancelAttempt = cancel
			break
		}
		if upErr == nil && upResp.StatusCode >= 500 {
			if attempt < attempts-1 {
				_ = upResp.Body.Close()
				cancel()
				continue
			}
			cancelAttempt = cancel
			break
		}
		cancel()
		if errors.Is(upErr, ErrBlockedSSRF) || errors.Is(upErr, errPayloadTooLarge) {
			break
		}
	}
	upSpan.End()

	if upErr != nil {
		if useIdempotency {
			e.Idempotency.Release(context.WithoutCancel(r), apiKey.ID, idemKey)
		}
		if errors.Is(upErr, errPayloadTooLarge) {
			releaseQuota()
			return attachTrace(jsonError(http.StatusRequestEntityTooLarge, "payload_too_large", "Request body exceeds maximum allowed size.", requestID))
		}
		if errors.Is(upErr, ErrBlockedSSRF) {
			releaseQuota()
		}
		if e.Breaker.RecordFailure(targetURL.Host) {
			metrics.Default.CircuitBreakerTrips.Add(1)
			e.notifyCircuitOpened(ctx, &project, targetURL.Host, upErr.Error())
		}
		metrics.Default.UpstreamErrors.Add(1)
		if errors.Is(upErr, context.DeadlineExceeded) || strings.Contains(upErr.Error(), "Timeout") {
			metrics.Default.RecordRequest(http.StatusGatewayTimeout, time.Since(start).Milliseconds())
			e.publishEvent(r, requestID, apiKey, &project, matched, http.StatusGatewayTimeout, 0, start, 0, "upstream_timeout")
			return attachTrace(jsonError(http.StatusGatewayTimeout, "upstream_timeout", "Upstream service timed out.", requestID))
		}
		metrics.Default.RecordRequest(http.StatusBadGateway, time.Since(start).Milliseconds())
		e.publishEvent(r, requestID, apiKey, &project, matched, http.StatusBadGateway, 0, start, 0, "upstream_error")
		return attachTrace(jsonError(http.StatusBadGateway, "upstream_error", "Upstream service request failed.", requestID))
	}

	span.SetAttributes(attribute.Int("http.response.status_code", upResp.StatusCode))
	metrics.Default.RecordRequest(upResp.StatusCode, time.Since(start).Milliseconds())
	if upResp.StatusCode >= 500 {
		if e.Breaker.RecordFailure(targetURL.Host) {
			metrics.Default.CircuitBreakerTrips.Add(1)
			e.notifyCircuitOpened(ctx, &project, targetURL.Host, fmt.Sprintf("upstream returned HTTP %d", upResp.StatusCode))
		}
	} else {
		e.Breaker.RecordSuccess(targetURL.Host)
	}

	contentType := upResp.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	safeRespHeaders := make(map[string]string)
	for k, vals := range upResp.Header {
		if isHopByHopHeader(k) || strings.EqualFold(k, "Content-Length") || strings.EqualFold(k, "Content-Type") {
			continue
		}
		if len(vals) > 0 {
			safeRespHeaders[k] = vals[0]
		}
	}

	// If idempotency replay caching is active on a non-5xx response, capture body so future
	// retries receive the exact cached response.
	if useIdempotency {
		defer upResp.Body.Close()
		if cancelAttempt != nil {
			defer cancelAttempt()
		}
		respBody, readErr := io.ReadAll(io.LimitReader(upResp.Body, maxRequestBodyBytes))
		if readErr != nil {
			e.Idempotency.Release(context.WithoutCancel(r), apiKey.ID, idemKey)
			e.publishEvent(r, requestID, apiKey, &project, matched, http.StatusBadGateway, upResp.StatusCode, start, int64(len(respBody)), "upstream_read_error")
			return attachTrace(jsonError(http.StatusBadGateway, "upstream_read_error", "Failed to read upstream response.", requestID))
		}
		if upResp.StatusCode < 500 {
			e.Idempotency.Complete(context.WithoutCancel(r), apiKey.ID, idemKey, idemHash, upResp.StatusCode, contentType, safeRespHeaders, respBody)
		} else {
			e.Idempotency.Release(context.WithoutCancel(r), apiKey.ID, idemKey)
		}
		e.publishEvent(r, requestID, apiKey, &project, matched, upResp.StatusCode, upResp.StatusCode, start, int64(len(respBody)), "")

		resp := web.Stream(func(w io.Writer) error {
			_, err := w.Write(respBody)
			return err
		}).
			WithStatus(upResp.StatusCode).
			WithHeader("Content-Type", contentType).
			WithHeader("X-Request-Id", requestID)
		for k, v := range safeRespHeaders {
			resp = resp.WithHeader(k, v)
		}
		for k, v := range rlHeaders {
			resp = resp.WithHeader(k, v)
		}
		return attachTrace(resp)
	}

	// Streaming response (including SSE flush support when Content-Type is text/event-stream)
	isSSE := strings.HasPrefix(strings.ToLower(contentType), "text/event-stream")
	// Transfer concurrency release ownership into the stream callback so the slot stays
	// held until the response finishes streaming.
	streamRelease := releaseConcurrency
	releaseConcurrency = nil

	resp := web.Stream(func(w io.Writer) error {
		defer upResp.Body.Close()
		if cancelAttempt != nil {
			defer cancelAttempt()
		}
		if streamRelease != nil {
			defer streamRelease()
		}

		var n int64
		var copyErr error
		if isSSE {
			n, copyErr = copyWithFlush(w, io.LimitReader(upResp.Body, maxRequestBodyBytes))
		} else {
			n, copyErr = io.Copy(w, io.LimitReader(upResp.Body, maxRequestBodyBytes))
		}
		if copyErr != nil {
			e.publishEvent(r, requestID, apiKey, &project, matched, http.StatusBadGateway, upResp.StatusCode, start, n, "upstream_read_error")
			return copyErr
		}
		e.publishEvent(r, requestID, apiKey, &project, matched, upResp.StatusCode, upResp.StatusCode, start, n, "")
		return nil
	}).WithStatus(upResp.StatusCode).
		WithHeader("Content-Type", contentType).
		WithHeader("X-Request-Id", requestID)

	for k, v := range safeRespHeaders {
		resp = resp.WithHeader(k, v)
	}
	for k, v := range rlHeaders {
		resp = resp.WithHeader(k, v)
	}
	return attachTrace(resp)
}

func copyWithFlush(dst io.Writer, src io.Reader) (int64, error) {
	flusher, _ := dst.(http.Flusher)
	buf := make([]byte, 4096)
	var written int64
	for {
		nr, er := src.Read(buf)
		if nr > 0 {
			nw, ew := dst.Write(buf[:nr])
			if nw > 0 {
				written += int64(nw)
			}
			if flusher != nil {
				flusher.Flush()
			}
			if ew != nil {
				return written, ew
			}
			if nr != nw {
				return written, io.ErrShortWrite
			}
		}
		if er != nil {
			if errors.Is(er, io.EOF) {
				return written, nil
			}
			return written, er
		}
	}
}

func buildRateLimitHeaders(dec RateLimitDecision) map[string]string {
	headers := map[string]string{
		"X-RateLimit-Limit":     strconv.Itoa(dec.Limit),
		"X-RateLimit-Remaining": strconv.Itoa(dec.Remaining),
		"X-RateLimit-Reset":     strconv.FormatInt(dec.ResetUnix, 10),
	}
	policy := dec.PolicyName
	if policy == "" {
		policy = "default"
	}
	window := dec.WindowSeconds
	if window <= 0 {
		window = 60
	}
	resetDelta := dec.ResetUnix - time.Now().Unix()
	if resetDelta < 0 {
		resetDelta = 0
	}
	headers["RateLimit-Policy"] = fmt.Sprintf("%q;q=%d;w=%d", policy, dec.Limit, window)
	headers["RateLimit"] = fmt.Sprintf("%q;r=%d;t=%d", policy, dec.Remaining, resetDelta)
	return headers
}

func (e *Engine) notifyCircuitOpened(ctx context.Context, project *models.Project, host, summary string) {
	if e.Alerts == nil {
		return
	}
	e.Alerts.PublishCircuitOpened(ctx, UpstreamAlert{
		OrganizationID: project.OrganizationID,
		ProjectID:      project.ID,
		ProjectName:    project.Name,
		UpstreamHost:   host,
		ErrorSummary:   summary,
	})
}

func (e *Engine) publishEvent(ctx context.Context, requestID string, key *models.APIKey, project *models.Project, matched *MatchedRoute, statusCode, upstreamStatus int, start time.Time, respBytes int64, errCat string) {
	if e.Publisher == nil {
		return
	}
	e.Publisher.Publish(ctx, UsageEvent{
		EventID:        uuid.New(),
		RequestID:      requestID,
		OrganizationID: project.OrganizationID,
		ProjectID:      project.ID,
		APIKeyID:       key.ID,
		ClientID:       key.ClientID,
		Method:         matched.Route.Method,
		MatchedRoute:   matched.Route.PublicPath,
		StatusCode:     statusCode,
		UpstreamStatus: upstreamStatus,
		LatencyMS:      time.Since(start).Milliseconds(),
		ResponseBytes:  respBytes,
		ErrorCategory:  errCat,
		Environment:    project.Environment,
		OccurredAt:     date.Now(ctx).UTC(),
	})
}

func extractAPIKey(req *http.Request) string {
	if authz := req.Header.Get("Authorization"); strings.HasPrefix(strings.ToLower(authz), "bearer ") {
		return strings.TrimSpace(authz[7:])
	}
	return strings.TrimSpace(req.Header.Get("X-API-Key"))
}

func buildUpstreamURL(baseURL, upstreamPath, rawQuery string) (*url.URL, error) {
	u, err := url.Parse(strings.TrimRight(baseURL, "/") + "/" + strings.TrimLeft(upstreamPath, "/"))
	if err != nil {
		return nil, err
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return nil, errors.New("unsupported upstream scheme")
	}
	u.RawQuery = rawQuery
	return u, nil
}

func copySafeHeaders(dst, src http.Header) {
	for k, vals := range src {
		if isHopByHopHeader(k) ||
			strings.EqualFold(k, "Authorization") ||
			strings.EqualFold(k, "X-API-Key") ||
			strings.EqualFold(k, "Cookie") ||
			strings.EqualFold(k, "Host") ||
			strings.HasPrefix(strings.ToLower(k), "x-forwarded-") {
			continue
		}
		for _, v := range vals {
			dst.Add(k, v)
		}
	}
}

func isHopByHopHeader(h string) bool {
	switch strings.ToLower(h) {
	case "connection", "proxy-connection", "keep-alive", "proxy-authenticate", "proxy-authorization", "te", "trailer", "transfer-encoding", "upgrade":
		return true
	default:
		return false
	}
}
