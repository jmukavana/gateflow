package metrics

import (
	"crypto/subtle"
	"net/http"
	"strings"

	"go.laravel.com/web"

	"app/services"
	svcmetrics "app/services/metrics"
)

func Show(r *web.Request) *web.Response {
	if svcs := services.From(r); svcs != nil && svcs.MetricsToken != "" {
		authz := strings.TrimSpace(r.Header.Get("Authorization"))
		const prefix = "Bearer "
		if len(authz) <= len(prefix) || !strings.EqualFold(authz[:len(prefix)], prefix) {
			return web.Text("Unauthorized").WithStatus(http.StatusUnauthorized).
				WithHeader("WWW-Authenticate", `Bearer realm="metrics"`)
		}
		provided := strings.TrimSpace(authz[len(prefix):])
		if subtle.ConstantTimeCompare([]byte(provided), []byte(svcs.MetricsToken)) != 1 {
			return web.Text("Unauthorized").WithStatus(http.StatusUnauthorized).
				WithHeader("WWW-Authenticate", `Bearer realm="metrics"`)
		}
	}

	return web.Text(svcmetrics.Default.RenderPrometheus()).
		WithHeader("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
}
