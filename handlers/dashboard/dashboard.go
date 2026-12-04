package dashboard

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

	filter := actions.AnalyticsFilter{OrganizationID: org.ID}
	summary, _ := actions.QueryAnalyticsSummary(r, filter)
	endpoints, _ := actions.QueryTopEndpoints(r, filter, 5)
	consumers, _ := actions.QueryTopConsumers(r, filter, 5)
	statuses, _ := actions.QueryStatusDistribution(r, filter)
	series, _ := actions.QueryRequestsOverTime(r, filter)

	activeKeys, _ := model.Query[models.APIKey]().
		Where("organization_id", "=", org.ID).
		WhereNull("revoked_at").
		Count(r)

	recentEvents, _ := model.Query[models.RequestEvent]().
		Where("organization_id", "=", org.ID).
		OrderByDesc("id").
		Limit(10).
		Get(r)

	quotas, _ := model.Query[models.MonthlyQuota]().
		Where("organization_id", "=", org.ID).
		OrderByDesc("used_count").
		Limit(5).
		Get(r)

	return inertia.Render("Dashboard/Index", inertia.Props{
		"organization":       org,
		"summary":            summary,
		"activeKeysCount":    activeKeys,
		"topEndpoints":       endpoints,
		"topConsumers":       consumers,
		"statusDistribution": statuses,
		"timeSeries":         series,
		"recentEvents":       recentEvents,
		"quotas":             quotas,
	})
}
