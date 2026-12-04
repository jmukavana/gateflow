package gateway

import (
	"net/url"
	"sync/atomic"

	"app/models"
)

var balancerCounter atomic.Uint64

// SelectUpstreamBaseURL chooses an active upstream target URL using deterministic
// weighted round-robin while automatically skipping targets whose circuit breaker
// is currently open. Falls back to project.UpstreamBaseURL when no pool targets exist.
func SelectUpstreamBaseURL(project *models.Project, upstreams []models.ProjectUpstream, breaker *CircuitBreaker) string {
	if len(upstreams) == 0 {
		return project.UpstreamBaseURL
	}

	healthy := make([]models.ProjectUpstream, 0, len(upstreams))
	totalWeight := 0
	for _, u := range upstreams {
		if !u.IsActive || u.URL == "" {
			continue
		}
		w := u.Weight
		if w <= 0 {
			w = 1
		}
		if breaker != nil {
			if parsed, err := url.Parse(u.URL); err == nil && parsed.Host != "" {
				if !breaker.IsHostHealthy(parsed.Host) {
					continue
				}
			}
		}
		u.Weight = w
		healthy = append(healthy, u)
		totalWeight += w
	}

	// If every pooled target is currently open, fall back to the first active target
	// so the caller's Breaker.Allow() check cleanly emits 503 upstream_circuit_open.
	if len(healthy) == 0 {
		for _, u := range upstreams {
			if u.IsActive && u.URL != "" {
				return u.URL
			}
		}
		return project.UpstreamBaseURL
	}

	if len(healthy) == 1 || totalWeight <= 0 {
		return healthy[0].URL
	}

	slot := int((balancerCounter.Add(1) - 1) % uint64(totalWeight))
	acc := 0
	for _, u := range healthy {
		acc += u.Weight
		if slot < acc {
			return u.URL
		}
	}
	return healthy[0].URL
}
