package projectupstreams

import (
	"net/http"

	"github.com/google/uuid"
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/services"
)

type StoreUpstream struct {
	Name            string  `json:"name"`
	URL             string  `json:"url"`
	Weight          int     `json:"weight"`
	HealthCheckPath *string `json:"health_check_path"`
}

func (f *StoreUpstream) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.URL, rule.Required, rule.URL, rule.Max(512)),
		rule.Field(&f.Weight, rule.Min(1), rule.Max(1000)),
	)
}

func Store(r *web.Request) *web.Response {
	project, err := model.FromRoute[models.Project](r, "project")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ManageProject(r, &project)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StoreUpstream]()
	if err != nil {
		return web.Fail(err)
	}

	weight := form.Weight
	if weight <= 0 {
		weight = 100
	}
	target := models.ProjectUpstream{
		UUID:            uuid.New(),
		ProjectID:       project.ID,
		Name:            form.Name,
		URL:             form.URL,
		Weight:          weight,
		IsActive:        true,
		HealthCheckPath: form.HealthCheckPath,
	}
	if err := model.Create(r, &target); err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	_ = actions.RecordAuditLog(r, &project.OrganizationID, &user.ID, "project_upstream.created", "project_upstream", target.UUID.String(), map[string]any{"url": target.URL, "weight": target.Weight}, r.IP())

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
	if err := auth.Authorize(r, models.ManageProject(r, &project)); err != nil {
		return web.Fail(err)
	}

	target, err := model.FromRoute[models.ProjectUpstream](r, "upstream")
	if err != nil {
		return web.Fail(err)
	}
	if target.ProjectID != project.ID {
		return web.Abort(http.StatusNotFound)
	}

	if err := model.Delete(r, &target); err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	_ = actions.RecordAuditLog(r, &project.OrganizationID, &user.ID, "project_upstream.deleted", "project_upstream", target.UUID.String(), map[string]any{"url": target.URL}, r.IP())

	if svcs := services.From(r); svcs != nil && svcs.Gateway != nil && svcs.Gateway.Config != nil {
		svcs.Gateway.Config.InvalidateProject(r, project.OrganizationID, project.Slug)
	}

	return web.RedirectRoute("projects.show", "project", project.ID)
}
