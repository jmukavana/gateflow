package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/gateway"
	"app/handlers/mgmtapi"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)
	route.Any("/gw/{project}/{path...}", gateway.Handle)

	route.Prefix("/v1").Group(func(route *routing.Router) {
		route.Get("/projects", mgmtapi.ListProjects)
		route.Post("/projects", mgmtapi.CreateProject)
		route.Get("/projects/{project}/routes", mgmtapi.ListRoutes)
		route.Post("/projects/{project}/routes", mgmtapi.CreateRoute)
		route.Get("/projects/{project}/upstreams", mgmtapi.ListUpstreams)
		route.Post("/projects/{project}/upstreams", mgmtapi.CreateUpstream)
		route.Get("/audit-logs", mgmtapi.ListAuditLogs)
	})
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
