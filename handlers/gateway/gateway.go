package gateway

import (
	"go.laravel.com/web"

	"app/services"
)

func Handle(r *web.Request) *web.Response {
	return services.From(r).Gateway.Handle(r)
}
