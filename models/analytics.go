package models

import (
	"time"

	"github.com/google/uuid"
)

type RequestEvent struct {
	ID             int64     `json:"id"`
	EventID        uuid.UUID `json:"event_id"`
	RequestID      string    `json:"request_id"`
	OrganizationID int64     `json:"organization_id"`
	ProjectID      int64     `json:"project_id"`
	APIKeyID       int64     `json:"api_key_id"`
	ClientID       *int64    `json:"client_id"`
	Method         string    `json:"method"`
	MatchedRoute   string    `json:"matched_route"`
	StatusCode     int       `json:"status_code"`
	UpstreamStatus int       `json:"upstream_status"`
	LatencyMS      int64     `json:"latency_ms"`
	ResponseBytes  int64     `json:"response_bytes"`
	ErrorCategory  string    `json:"error_category"`
	Environment    string    `json:"environment"`
	OccurredAt     time.Time `json:"occurred_at"`
	CreatedAt      time.Time `json:"created_at"`
}

type EndpointMetric struct {
	ID              int64     `json:"id"`
	OrganizationID  int64     `json:"organization_id"`
	ProjectID       int64     `json:"project_id"`
	BucketHour      time.Time `json:"bucket_hour"`
	Method          string    `json:"method"`
	MatchedRoute    string    `json:"matched_route"`
	TotalRequests   int64     `json:"total_requests"`
	SuccessRequests int64     `json:"success_requests"`
	FailedRequests  int64     `json:"failed_requests"`
	TotalLatencyMS  int64     `json:"total_latency_ms"`
	MaxLatencyMS    int64     `json:"max_latency_ms"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type UsageAggregate struct {
	ID              int64     `json:"id"`
	OrganizationID  int64     `json:"organization_id"`
	ProjectID       int64     `json:"project_id"`
	APIKeyID        int64     `json:"api_key_id"`
	BucketDate      time.Time `json:"bucket_date"`
	TotalRequests   int64     `json:"total_requests"`
	SuccessRequests int64     `json:"success_requests"`
	FailedRequests  int64     `json:"failed_requests"`
	TotalLatencyMS  int64     `json:"total_latency_ms"`
	UpdatedAt       time.Time `json:"updated_at"`
}
