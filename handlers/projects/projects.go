package projects

import (
	"net/http"

	"go.laravel.com/auth"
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

type StoreProject struct {
	Name            string  `json:"name"`
	Description     *string `json:"description"`
	Environment     string  `json:"environment"`
	UpstreamBaseURL string  `json:"upstream_base_url"`
	TimeoutMS       int     `json:"timeout_ms"`
	MaxRetries      int     `json:"max_retries"`
}

func (f *StoreProject) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Environment, rule.Required, rule.In(models.EnvDevelopment, models.EnvStaging, models.EnvProduction)),
		rule.Field(&f.UpstreamBaseURL, rule.Required, rule.URL, rule.Max(512)),
	)
}

type UpdateProject struct {
	Name                 string  `json:"name"`
	Description          *string `json:"description"`
	Environment          string  `json:"environment"`
	UpstreamBaseURL      string  `json:"upstream_base_url"`
	Status               string  `json:"status"`
	TimeoutMS            int     `json:"timeout_ms"`
	MaxRetries           int     `json:"max_retries"`
	FailOpenOnRedisError *bool   `json:"fail_open_on_redis_error"`
}

func (f *UpdateProject) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Environment, rule.Required, rule.In(models.EnvDevelopment, models.EnvStaging, models.EnvProduction)),
		rule.Field(&f.UpstreamBaseURL, rule.Required, rule.URL, rule.Max(512)),
		rule.Field(&f.Status, rule.Required, rule.In(models.ProjectActive, models.ProjectDisabled)),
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

	projects, err := model.Query[models.Project]().
		Where("organization_id", "=", org.ID).
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Projects/Index", inertia.Props{
		"organization": org,
		"projects":     projects,
	})
}

func Store(r *web.Request) *web.Response {
	org, member, err := middleware.ResolveActiveOrganization(r)
	if err != nil {
		return web.Fail(err)
	}
	if org == nil || member == nil {
		return web.Abort(http.StatusForbidden)
	}
	if models.RoleRank(member.Role) < models.RoleRank(models.RoleDeveloper) {
		return web.Abort(http.StatusForbidden)
	}

	form, err := r.Validate[StoreProject]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	project, err := actions.CreateProject(r, org.ID, user.ID, form.Name, form.Environment, form.UpstreamBaseURL, form.Description, form.TimeoutMS, form.MaxRetries, r.IP())
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("projects.show", "project", project.ID)
}

func Show(r *web.Request) *web.Response {
	project, err := model.FromRoute[models.Project](r, "project")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ViewProject(r, &project)); err != nil {
		return web.Fail(err)
	}

	routes, err := model.Query[models.UpstreamRoute]().
		Where("project_id", "=", project.ID).
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	keys, err := model.Query[models.APIKey]().
		Where("project_id", "=", project.ID).
		With("scopes", "plan").
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	_ = actions.EnsureDefaultPlans(r)
	plans, _ := model.Query[models.Plan]().OrderBy("id").Get(r)
	rateLimits, _ := model.Query[models.RateLimitRule]().
		Where("organization_id", "=", project.OrganizationID).
		Where("project_id", "=", project.ID).
		OrderByDesc("priority").
		Get(r)
	summary, _ := actions.QueryAnalyticsSummary(r, actions.AnalyticsFilter{
		OrganizationID: project.OrganizationID,
		ProjectID:      project.ID,
	})
	topEndpoints, _ := actions.QueryTopEndpoints(r, actions.AnalyticsFilter{
		OrganizationID: project.OrganizationID,
		ProjectID:      project.ID,
	}, 5)

	upstreams, _ := model.Query[models.ProjectUpstream]().
		Where("project_id", "=", project.ID).
		OrderBy("id").
		Get(r)

	return inertia.Render("Projects/Show", inertia.Props{
		"project":      project,
		"routes":       routes,
		"upstreams":    upstreams,
		"apiKeys":      keys,
		"plans":        plans,
		"rateLimits":   rateLimits,
		"summary":      summary,
		"topEndpoints": topEndpoints,
	})
}

func Update(r *web.Request) *web.Response {
	project, err := model.FromRoute[models.Project](r, "project")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ManageProject(r, &project)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateProject]()
	if err != nil {
		return web.Fail(err)
	}

	project.Name = form.Name
	project.Description = form.Description
	project.Environment = form.Environment
	project.UpstreamBaseURL = form.UpstreamBaseURL
	project.Status = form.Status
	if form.TimeoutMS > 0 {
		project.TimeoutMS = form.TimeoutMS
	}
	if form.MaxRetries >= 0 {
		project.MaxRetries = form.MaxRetries
	}
	if form.FailOpenOnRedisError != nil {
		project.FailOpenOnRedisError = *form.FailOpenOnRedisError
	}

	if err := model.Save(r, &project); err != nil {
		return web.Fail(err)
	}
	if svcs := services.From(r); svcs != nil && svcs.Gateway != nil && svcs.Gateway.Config != nil {
		svcs.Gateway.Config.InvalidateProject(r, project.OrganizationID, project.Slug)
	}

	return web.RedirectRoute("projects.show", "project", project.ID)
}

func Destroy(r *web.Request) *web.Response {
	project, err := model.FromRoute[models.Project](r, "project")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.DeleteProject(r, &project)); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &project); err != nil {
		return web.Fail(err)
	}
	if svcs := services.From(r); svcs != nil && svcs.Gateway != nil && svcs.Gateway.Config != nil {
		svcs.Gateway.Config.InvalidateProject(r, project.OrganizationID, project.Slug)
	}

	return web.RedirectRoute("projects.index")
}
