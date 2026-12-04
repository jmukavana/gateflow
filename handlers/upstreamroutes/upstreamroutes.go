package upstreamroutes

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

type StoreRoute struct {
	Method         string   `json:"method"`
	PublicPath     string   `json:"public_path"`
	UpstreamPath   string   `json:"upstream_path"`
	RequiredScopes []string `json:"required_scopes"`
	IsEnabled      *bool    `json:"is_enabled"`
}

func (f *StoreRoute) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Method, rule.Required, rule.In("GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS")),
		rule.Field(&f.PublicPath, rule.Required, rule.Max(255)),
		rule.Field(&f.UpstreamPath, rule.Required, rule.Max(255)),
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

	form, err := r.Validate[StoreRoute]()
	if err != nil {
		return web.Fail(err)
	}

	enabled := true
	if form.IsEnabled != nil {
		enabled = *form.IsEnabled
	}

	var scopesJSON *string
	if len(form.RequiredScopes) > 0 {
		raw, err := json.Marshal(form.RequiredScopes)
		if err == nil {
			s := string(raw)
			scopesJSON = &s
		}
	}

	route := models.UpstreamRoute{
		UUID:           uuid.New(),
		ProjectID:      project.ID,
		Method:         strings.ToUpper(form.Method),
		PublicPath:     ensureLeadingSlash(form.PublicPath),
		UpstreamPath:   ensureLeadingSlash(form.UpstreamPath),
		RequiredScopes: scopesJSON,
		IsEnabled:      enabled,
	}
	if err := model.Create(r, &route); err != nil {
		return web.Fail(err)
	}
	if svcs := services.From(r); svcs != nil && svcs.Gateway != nil && svcs.Gateway.Config != nil {
		svcs.Gateway.Config.InvalidateProject(r, project.OrganizationID, project.Slug)
	}

	return web.RedirectRoute("projects.show", "project", project.ID)
}

func Update(r *web.Request) *web.Response {
	project, err := model.FromRoute[models.Project](r, "project")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ManageProject(r, &project)); err != nil {
		return web.Fail(err)
	}

	route, err := model.FromRoute[models.UpstreamRoute](r, "route")
	if err != nil {
		return web.Fail(err)
	}
	if route.ProjectID != project.ID {
		return web.Abort(http.StatusNotFound)
	}

	form, err := r.Validate[StoreRoute]()
	if err != nil {
		return web.Fail(err)
	}

	route.Method = strings.ToUpper(form.Method)
	route.PublicPath = ensureLeadingSlash(form.PublicPath)
	route.UpstreamPath = ensureLeadingSlash(form.UpstreamPath)
	if form.IsEnabled != nil {
		route.IsEnabled = *form.IsEnabled
	}
	if len(form.RequiredScopes) > 0 {
		raw, _ := json.Marshal(form.RequiredScopes)
		s := string(raw)
		route.RequiredScopes = &s
	} else {
		route.RequiredScopes = nil
	}

	if err := model.Save(r, &route); err != nil {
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
	if err := auth.Authorize(r, models.ManageProject(r, &project)); err != nil {
		return web.Fail(err)
	}

	route, err := model.FromRoute[models.UpstreamRoute](r, "route")
	if err != nil {
		return web.Fail(err)
	}
	if route.ProjectID != project.ID {
		return web.Abort(http.StatusNotFound)
	}

	if err := model.Delete(r, &route); err != nil {
		return web.Fail(err)
	}
	if svcs := services.From(r); svcs != nil && svcs.Gateway != nil && svcs.Gateway.Config != nil {
		svcs.Gateway.Config.InvalidateProject(r, project.OrganizationID, project.Slug)
	}

	return web.RedirectRoute("projects.show", "project", project.ID)
}

func ensureLeadingSlash(p string) string {
	p = strings.TrimSpace(p)
	if !strings.HasPrefix(p, "/") {
		return "/" + p
	}
	return p
}
