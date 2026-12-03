package gateway_test

import (
	"net/netip"
	"testing"

	"app/models"
	"app/services/gateway"
)

func TestIsBlockedIP(t *testing.T) {
	blocked := []string{
		"127.0.0.1",
		"10.0.0.5",
		"172.16.0.1",
		"192.168.1.10",
		"169.254.169.254",
		"100.64.0.1",
		"::1",
		"fc00::1",
		"fe80::1",
		"0.0.0.0",
	}
	for _, s := range blocked {
		ip := netip.MustParseAddr(s)
		if !gateway.IsBlockedIP(ip) {
			t.Errorf("expected IP %s to be blocked", s)
		}
	}

	allowed := []string{
		"8.8.8.8",
		"1.1.1.1",
		"93.184.216.34",
		"2606:4700:4700::1111",
	}
	for _, s := range allowed {
		ip := netip.MustParseAddr(s)
		if gateway.IsBlockedIP(ip) {
			t.Errorf("expected public IP %s to be allowed", s)
		}
	}
}

func TestMatchRoute(t *testing.T) {
	routes := []models.UpstreamRoute{
		{Method: "GET", PublicPath: "/payments", UpstreamPath: "/api/payments", IsEnabled: true},
		{Method: "GET", PublicPath: "/payments/{id}", UpstreamPath: "/api/v2/payments/{id}", IsEnabled: true},
		{Method: "POST", PublicPath: "/payments", UpstreamPath: "/api/payments", IsEnabled: false},
	}

	m, ok := gateway.MatchRoute(routes, "GET", "/payments/pay_123")
	if !ok {
		t.Fatal("expected route match")
	}
	if m.UpstreamPath != "/api/v2/payments/pay_123" {
		t.Fatalf("unexpected upstream path: %s", m.UpstreamPath)
	}

	if _, ok := gateway.MatchRoute(routes, "POST", "/payments"); ok {
		t.Fatal("expected disabled route not to match")
	}
}
