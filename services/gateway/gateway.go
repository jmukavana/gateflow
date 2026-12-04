package gateway

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/propagation"

	"app/actions"
	"app/models"
	"app/services/metrics"
)

const maxRequestBodyBytes = 10 << 20 // 10 MiB

type RateLimitDecision struct {
	Allowed    bool
	Limit      int
	Remaining  int
	ResetUnix  int64
	RetryAfter int
}

type RateLimiter interface {
	Check(ctx context.Context, key *models.APIKey, project *models.Project, route *models.UpstreamRoute) (RateLimitDecision, error)
}

type QuotaManager interface {
	Reserve(ctx context.Context, key *models.APIKey, project *models.Project) (remaining int64, allowed bool, err error)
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
	AllowLoopback bool
	Breaker       *CircuitBreaker
	Keys          *KeyCache
	Limiter       RateLimiter
	Quotas        QuotaManager
	Publisher     UsagePublisher
}

func NewEngine(pepper string, allowLoopback bool) *Engine {
	return &Engine{
		Pepper:        pepper,
		AllowLoopback: allowLoopback,
		Breaker:       NewCircuitBreaker(5, 30*time.Second),
	}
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

func (e *Engine) Handle(r *web.Request) *web.Response {
	start := time.Now()
	metrics.Default.ActiveRequests.Add(1)
	defer metrics.Default.ActiveRequests.Add(-1)

	ctx, span := otel.Tracer("gateflow/gateway").Start(r, "gateway.handle")
	defer span.End()

	requestID := strings.TrimSpace(r.Header.Get("X-Request-Id"))
	if requestID == "" {
		requestID = uuid.NewString()
	}
	span.SetAttributes(attribute.String("gateflow.request_id", requestID))

	rawKey := extractAPIKey(r.Request)
	if rawKey == "" {
		return jsonError(http.StatusUnauthorized, "missing_api_key", "API key is required.", requestID)
	}

	var apiKey *models.APIKey
	var grantedScopes []string
	var err error
	if e.Keys != nil {
		apiKey, grantedScopes, err = e.Keys.Verify(r, rawKey, e.Pepper)
	} else {
		apiKey, grantedScopes, err = actions.VerifyAPIKey(r, rawKey, e.Pepper)
	}
	if err != nil {
		return jsonError(http.StatusUnauthorized, "invalid_api_key", "The provided API key is invalid, expired, or revoked.", requestID)
	}

	projectSlug := r.PathValue("project")
	project, err := model.Query[models.Project]().
		Where("slug", "=", projectSlug).
		Where("organization_id", "=", apiKey.OrganizationID).
		Where("status", "=", models.ProjectActive).
		First(r)
	if err != nil {
		var notFound *db.NotFoundError
		if errors.As(err, &notFound) {
			return jsonError(http.StatusNotFound, "project_not_found", "Unknown or inactive project.", requestID)
		}
		return jsonError(http.StatusServiceUnavailable, "gateway_error", "Unable to resolve project.", requestID)
	}
	if project.ID != apiKey.ProjectID {
		return jsonError(http.StatusForbidden, "project_mismatch", "API key is not authorized for this project.", requestID)
	}

	routes, err := model.Query[models.UpstreamRoute]().
		Where("project_id", "=", project.ID).
		Where("is_enabled", "=", true).
		Get(r)
	if err != nil {
		return jsonError(http.StatusServiceUnavailable, "gateway_error", "Unable to load project routes.", requestID)
	}

	relPath := "/" + strings.TrimPrefix(r.PathValue("path"), "/")
	matched, ok := MatchRoute(routes, r.Method, relPath)
	if !ok {
		return jsonError(http.StatusNotFound, "route_not_found", "No matching route found for this method and path.", requestID)
	}

	if !actions.HasRequiredScopes(grantedScopes, matched.RequiredScopes) {
		return jsonError(http.StatusForbidden, "insufficient_scope", "API key lacks required scope for this endpoint.", requestID)
	}

	var rlHeaders map[string]string
	if e.Limiter != nil {
		dec, err := e.Limiter.Check(r, apiKey, &project, &matched.Route)
		if err != nil {
			return jsonError(http.StatusServiceUnavailable, "rate_limiter_unavailable", "Rate limiter unavailable.", requestID)
		}
		rlHeaders = map[string]string{
			"X-RateLimit-Limit":     strconv.Itoa(dec.Limit),
			"X-RateLimit-Remaining": strconv.Itoa(dec.Remaining),
			"X-RateLimit-Reset":     strconv.FormatInt(dec.ResetUnix, 10),
		}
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
			return resp
		}
	}

	if e.Quotas != nil {
		_, allowed, err := e.Quotas.Reserve(r, apiKey, &project)
		if err != nil {
			return jsonError(http.StatusServiceUnavailable, "quota_unavailable", "Quota service unavailable.", requestID)
		}
		if !allowed {
			metrics.Default.QuotaRejections.Add(1)
			metrics.Default.RecordRequest(http.StatusTooManyRequests, time.Since(start).Milliseconds())
			e.publishEvent(r, requestID, apiKey, &project, matched, http.StatusTooManyRequests, 0, start, 0, "quota_exceeded")
			return jsonError(http.StatusTooManyRequests, "quota_exceeded", "Monthly request quota exhausted.", requestID)
		}
	}

	targetURL, err := buildUpstreamURL(project.UpstreamBaseURL, matched.UpstreamPath, r.URL.RawQuery)
	if err != nil {
		return jsonError(http.StatusBadGateway, "invalid_upstream", "Invalid upstream destination.", requestID)
	}

	if !e.Breaker.Allow(targetURL.Host) {
		e.publishEvent(r, requestID, apiKey, &project, matched, http.StatusServiceUnavailable, 0, start, 0, "circuit_open")
		return jsonError(http.StatusServiceUnavailable, "upstream_circuit_open", "Upstream service temporarily unavailable.", requestID)
	}

	var bodyBytes []byte
	if r.Body != nil {
		limited := io.LimitReader(r.Body, maxRequestBodyBytes+1)
		bodyBytes, err = io.ReadAll(limited)
		if err != nil {
			return jsonError(http.StatusBadRequest, "invalid_body", "Failed to read request body.", requestID)
		}
		if len(bodyBytes) > maxRequestBodyBytes {
			return jsonError(http.StatusRequestEntityTooLarge, "payload_too_large", "Request body exceeds maximum allowed size.", requestID)
		}
	}

	timeout := time.Duration(project.TimeoutMS) * time.Millisecond
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	client := NewSafeHTTPClient(timeout, e.AllowLoopback)

	attempts := 1
	if IsIdempotentRequest(r.Method, r.Header) && project.MaxRetries > 0 {
		attempts += min(project.MaxRetries, 3)
	}

	var upResp *http.Response
	var upErr error
	for attempt := range attempts {
		if attempt > 0 {
			select {
			case <-r.Done():
				return jsonError(http.StatusGatewayTimeout, "client_canceled", "Client canceled request.", requestID)
			case <-time.After(RetryBackoff(attempt - 1)):
			}
		}

		req, err := http.NewRequestWithContext(ctx, r.Method, targetURL.String(), bytes.NewReader(bodyBytes))
		if err != nil {
			return jsonError(http.StatusBadGateway, "upstream_request_error", "Failed to construct upstream request.", requestID)
		}
		copySafeHeaders(req.Header, r.Header)
		otel.GetTextMapPropagator().Inject(ctx, propagation.HeaderCarrier(req.Header))
		req.Header.Set("X-Request-Id", requestID)
		if ip := r.IP(); ip != "" {
			req.Header.Set("X-Forwarded-For", ip)
		}

		upResp, upErr = client.Do(req)
		if upErr == nil && upResp.StatusCode < 500 {
			break
		}
		if upErr == nil && upResp.StatusCode >= 500 {
			if attempt < attempts-1 {
				_ = upResp.Body.Close()
				continue
			}
			break
		}
		if errors.Is(upErr, ErrBlockedSSRF) {
			break
		}
	}

	if upErr != nil {
		e.Breaker.RecordFailure(targetURL.Host)
		metrics.Default.UpstreamErrors.Add(1)
		if errors.Is(upErr, context.DeadlineExceeded) || strings.Contains(upErr.Error(), "Timeout") {
			metrics.Default.RecordRequest(http.StatusGatewayTimeout, time.Since(start).Milliseconds())
			e.publishEvent(r, requestID, apiKey, &project, matched, http.StatusGatewayTimeout, 0, start, 0, "upstream_timeout")
			return jsonError(http.StatusGatewayTimeout, "upstream_timeout", "Upstream service timed out.", requestID)
		}
		metrics.Default.RecordRequest(http.StatusBadGateway, time.Since(start).Milliseconds())
		e.publishEvent(r, requestID, apiKey, &project, matched, http.StatusBadGateway, 0, start, 0, "upstream_error")
		return jsonError(http.StatusBadGateway, "upstream_error", "Upstream service request failed.", requestID)
	}

	metrics.Default.RecordRequest(upResp.StatusCode, time.Since(start).Milliseconds())
	if upResp.StatusCode >= 500 {
		e.Breaker.RecordFailure(targetURL.Host)
	} else {
		e.Breaker.RecordSuccess(targetURL.Host)
	}

	contentType := upResp.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	resp := web.Stream(func(w io.Writer) error {
		defer upResp.Body.Close()
		n, copyErr := io.Copy(w, io.LimitReader(upResp.Body, maxRequestBodyBytes))
		if copyErr != nil {
			e.publishEvent(r, requestID, apiKey, &project, matched, http.StatusBadGateway, upResp.StatusCode, start, n, "upstream_read_error")
			return copyErr
		}
		e.publishEvent(r, requestID, apiKey, &project, matched, upResp.StatusCode, upResp.StatusCode, start, n, "")
		return nil
	}).WithStatus(upResp.StatusCode).
		WithHeader("Content-Type", contentType).
		WithHeader("X-Request-Id", requestID)

	for k, vals := range upResp.Header {
		if isHopByHopHeader(k) || strings.EqualFold(k, "Content-Length") || strings.EqualFold(k, "Content-Type") {
			continue
		}
		if len(vals) > 0 {
			resp = resp.WithHeader(k, vals[0])
		}
	}
	for k, v := range rlHeaders {
		resp = resp.WithHeader(k, v)
	}
	return resp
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
