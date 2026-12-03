package quotas

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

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

	quotas, err := model.Query[models.MonthlyQuota]().
		Where("organization_id", "=", org.ID).
		OrderByDesc("billing_period").
		OrderByDesc("used_count").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Quotas/Index", inertia.Props{
		"organization": org,
		"quotas":       quotas,
	})
}
