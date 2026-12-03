package metrics

import (
	"go.laravel.com/web"

	svcmetrics "app/services/metrics"
)

func Show(r *web.Request) *web.Response {
	return web.Text(svcmetrics.Default.RenderPrometheus()).
		WithHeader("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
}
