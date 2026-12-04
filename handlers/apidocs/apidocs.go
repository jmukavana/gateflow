package apidocs

import (
	"encoding/json"
	"fmt"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/middleware"
	"app/models"
)

func Guide(r *web.Request) *web.Response {
	org, _, err := middleware.ResolveActiveOrganization(r)
	if err != nil {
		return web.Fail(err)
	}
	if org == nil {
		return web.RedirectRoute("organizations.index")
	}

	projects, _ := model.Query[models.Project]().
		Where("organization_id", "=", org.ID).
		OrderBy("name").
		Get(r)

	appURL := strings.TrimRight(config.From(r).App.URL, "/")

	return inertia.Render("Docs/Index", inertia.Props{
		"organization": org,
		"projects":     projects,
		"appUrl":       appURL,
	})
}

func Page(r *web.Request) *web.Response {
	project, err := model.FromRoute[models.Project](r, "project")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ViewProject(r, &project)); err != nil {
		return web.Fail(err)
	}

	routes, err := model.Query[models.UpstreamRoute]().
		Where("project_id", "=", project.ID).
		Where("is_enabled", "=", true).
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	baseURL := strings.TrimRight(config.From(r).App.URL, "/") + "/api/gw/" + project.Slug

	return inertia.Render("Docs/Project", inertia.Props{
		"project": project,
		"routes":  routes,
		"baseUrl": baseURL,
	})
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
		Where("is_enabled", "=", true).
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	baseURL := strings.TrimRight(config.From(r).App.URL, "/") + "/api/gw/" + project.Slug
	paths := make(map[string]map[string]any)

	for _, rt := range routes {
		method := strings.ToLower(rt.Method)
		if paths[rt.PublicPath] == nil {
			paths[rt.PublicPath] = make(map[string]any)
		}
		var scopes []string
		if rt.RequiredScopes != nil && *rt.RequiredScopes != "" {
			_ = json.Unmarshal([]byte(*rt.RequiredScopes), &scopes)
		}
		paths[rt.PublicPath][method] = map[string]any{
			"summary": fmt.Sprintf("%s %s", rt.Method, rt.PublicPath),
			"security": []map[string][]string{
				{"ApiKeyAuth": scopes},
			},
			"responses": map[string]any{
				"200": map[string]any{"description": "Proxied upstream response"},
				"401": map[string]any{"description": "Invalid or missing API key"},
				"403": map[string]any{"description": "Insufficient API key scope"},
				"429": map[string]any{"description": "Rate limit or monthly quota exceeded"},
			},
		}
	}

	spec := map[string]any{
		"openapi": "3.0.3",
		"info": map[string]any{
			"title":   project.Name + " Gateway API",
			"version": "1.0.0",
		},
		"servers": []map[string]string{
			{"url": baseURL, "description": project.Environment},
		},
		"components": map[string]any{
			"securitySchemes": map[string]any{
				"ApiKeyAuth": map[string]any{
					"type":         "http",
					"scheme":       "bearer",
					"bearerFormat": "gf_live_...",
				},
			},
		},
		"paths": paths,
	}

	return web.JSON(spec)
}
