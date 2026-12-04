package analytics

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/middleware"
	"app/models"
)

type AnalyticsQuery struct {
	ProjectID   int64  `query:"project_id"`
	APIKeyID    int64  `query:"api_key_id"`
	Environment string `query:"environment"`
	Method      string `query:"method"`
	DateFrom    string `query:"date_from"`
	DateTo      string `query:"date_to"`
}

func Index(r *web.Request) *web.Response {
	org, _, err := middleware.ResolveActiveOrganization(r)
	if err != nil {
		return web.Fail(err)
	}
	if org == nil {
		return web.RedirectRoute("organizations.index")
	}

	q, _ := r.Query[AnalyticsQuery]()
	filter := actions.AnalyticsFilter{
		OrganizationID: org.ID,
		ProjectID:      q.ProjectID,
		APIKeyID:       q.APIKeyID,
		Environment:    q.Environment,
		Method:         q.Method,
		DateFrom:       q.DateFrom,
		DateTo:         q.DateTo,
	}

	summary, err := actions.QueryAnalyticsSummary(r, filter)
	if err != nil {
		return web.Fail(err)
	}
	endpoints, err := actions.QueryTopEndpoints(r, filter, 10)
	if err != nil {
		return web.Fail(err)
	}
	consumers, err := actions.QueryTopConsumers(r, filter, 10)
	if err != nil {
		return web.Fail(err)
	}
	statuses, err := actions.QueryStatusDistribution(r, filter)
	if err != nil {
		return web.Fail(err)
	}
	series, err := actions.QueryRequestsOverTime(r, filter)
	if err != nil {
		return web.Fail(err)
	}

	projects, _ := model.Query[models.Project]().Where("organization_id", "=", org.ID).OrderBy("name").Get(r)
	apiKeys, _ := model.Query[models.APIKey]().Where("organization_id", "=", org.ID).OrderBy("name").Get(r)

	return inertia.Render("Analytics/Index", inertia.Props{
		"organization":       org,
		"summary":            summary,
		"topEndpoints":       endpoints,
		"topConsumers":       consumers,
		"statusDistribution": statuses,
		"timeSeries":         series,
		"projects":           projects,
		"apiKeys":            apiKeys,
		"filters":            q,
	})
}
