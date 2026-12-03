package settings

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/middleware"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	org, _, err := middleware.ResolveActiveOrganization(r)
	if err != nil {
		return web.Fail(err)
	}
	if org == nil {
		return web.RedirectRoute("organizations.index")
	}

	_ = actions.EnsureDefaultPlans(r)
	plans, _ := model.Query[models.Plan]().OrderBy("id").Get(r)

	return inertia.Render("Settings/Index", inertia.Props{
		"organization": org,
		"plans":        plans,
	})
}
