package apikeys

import (
	"net/http"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/middleware"
	"app/models"
	"app/services"
)

type StoreAPIKey struct {
	Name         string     `json:"name"`
	Environment  string     `json:"environment"`
	PlanID       *int64     `json:"plan_id"`
	MonthlyQuota *int64     `json:"monthly_quota"`
	RateLimitRPM *int       `json:"rate_limit_rpm"`
	ExpiresAt    *time.Time `json:"expires_at"`
	Scopes       []string   `json:"scopes"`
	AllowedCIDRs []string   `json:"allowed_cidrs"`
}

func (f *StoreAPIKey) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Environment, rule.Required, rule.In("live", "test")),
	)
}

func Index(r *web.Request) *web.Response {
	org, _, err := middleware.ResolveActiveOrganization(r)
	if err != nil {
		return web.Fail(err)
	}
	if org == nil {
		return web.RedirectRoute("organizations.index")
	}

	keys, err := model.Query[models.APIKey]().
		Where("organization_id", "=", org.ID).
		With("project", "scopes", "plan").
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	projects, err := model.Query[models.Project]().
		Where("organization_id", "=", org.ID).
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	_ = actions.EnsureDefaultPlans(r)
	plans, _ := model.Query[models.Plan]().OrderBy("id").Get(r)
	clients, _ := model.Query[models.APIKeyClient]().Where("organization_id", "=", org.ID).OrderBy("name").Get(r)

	return inertia.Render("APIKeys/Index", inertia.Props{
		"organization": org,
		"apiKeys":      keys,
		"projects":     projects,
		"plans":        plans,
		"clients":      clients,
	})
}

func Store(r *web.Request) *web.Response {
	project, err := model.FromRoute[models.Project](r, "project")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ManageProject(r, &project)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StoreAPIKey]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	pepper := config.From(r).App.Key
	_, rawFullKey, err := actions.CreateAPIKey(r, actions.CreateAPIKeyParams{
		OrganizationID: project.OrganizationID,
		ProjectID:      project.ID,
		PlanID:         form.PlanID,
		Name:           form.Name,
		Environment:    form.Environment,
		MonthlyQuota:   form.MonthlyQuota,
		RateLimitRPM:   form.RateLimitRPM,
		ExpiresAt:      form.ExpiresAt,
		Scopes:         form.Scopes,
		AllowedCIDRs:   form.AllowedCIDRs,
		ActorUserID:    user.ID,
		IPAddress:      r.IP(),
	}, pepper)
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "created_api_key", rawFullKey)
	return web.RedirectRoute("projects.show", "project", project.ID)
}

func Destroy(r *web.Request) *web.Response {
	project, err := model.FromRoute[models.Project](r, "project")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ManageProject(r, &project)); err != nil {
		return web.Fail(err)
	}

	key, err := model.FromRoute[models.APIKey](r, "apikey")
	if err != nil {
		return web.Fail(err)
	}
	if key.ProjectID != project.ID {
		return web.Abort(http.StatusNotFound)
	}

	user := models.CurrentUser(r)
	if err := actions.RevokeAPIKey(r, &key, user.ID, r.IP()); err != nil {
		return web.Fail(err)
	}
	services.From(r).Gateway.Keys.Invalidate(r, key.Prefix)

	inertia.Flash(r, "toast", "API key revoked immediately.")
	return web.RedirectRoute("projects.show", "project", project.ID)
}
