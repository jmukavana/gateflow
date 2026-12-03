package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/gateway"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)
	route.Any("/gw/{project}/{path...}", gateway.Handle)
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
