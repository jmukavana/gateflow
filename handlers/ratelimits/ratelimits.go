package ratelimits

import (
	"net/http"

	"github.com/google/uuid"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/middleware"
	"app/models"
	"app/services"
)

type StoreRule struct {
	ProjectID     *int64  `json:"project_id"`
	APIKeyID      *int64  `json:"api_key_id"`
	EndpointID    *int64  `json:"endpoint_id"`
	Environment   *string `json:"environment"`
	Algorithm     string  `json:"algorithm"`
	MaxRequests   int     `json:"max_requests"`
	WindowSeconds int     `json:"window_seconds"`
	BurstCapacity *int    `json:"burst_capacity"`
	Priority      int     `json:"priority"`
}

func (f *StoreRule) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Algorithm, rule.Required, rule.In(models.AlgoFixedWindow, models.AlgoSlidingWindow, models.AlgoTokenBucket)),
		rule.Field(&f.MaxRequests, rule.Required, rule.Min(1)),
		rule.Field(&f.WindowSeconds, rule.Required, rule.Min(1)),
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

	rules, err := model.Query[models.RateLimitRule]().
		Where("organization_id", "=", org.ID).
		OrderByDesc("priority").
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

	apiKeys, _ := model.Query[models.APIKey]().
		Where("organization_id", "=", org.ID).
		WhereNull("revoked_at").
		OrderBy("name").
		Get(r)

	return inertia.Render("RateLimits/Index", inertia.Props{
		"organization": org,
		"rules":        rules,
		"projects":     projects,
		"apiKeys":      apiKeys,
	})
}

func Store(r *web.Request) *web.Response {
	org, member, err := middleware.ResolveActiveOrganization(r)
	if err != nil {
		return web.Fail(err)
	}
	if org == nil || member == nil || models.RoleRank(member.Role) < models.RoleRank(models.RoleAdmin) {
		return web.Abort(http.StatusForbidden)
	}

	form, err := r.Validate[StoreRule]()
	if err != nil {
		return web.Fail(err)
	}

	if form.ProjectID != nil {
		proj, err := model.Find[models.Project](r, *form.ProjectID)
		if err != nil || proj.OrganizationID != org.ID {
			return web.Abort(http.StatusNotFound)
		}
	}

	rl := models.RateLimitRule{
		UUID:           uuid.New(),
		OrganizationID: org.ID,
		ProjectID:      form.ProjectID,
		APIKeyID:       form.APIKeyID,
		EndpointID:     form.EndpointID,
		Environment:    form.Environment,
		Algorithm:      form.Algorithm,
		MaxRequests:    form.MaxRequests,
		WindowSeconds:  form.WindowSeconds,
		BurstCapacity:  form.BurstCapacity,
		Priority:       form.Priority,
		IsEnabled:      true,
	}
	if err := model.Create(r, &rl); err != nil {
		return web.Fail(err)
	}
	if svcs := services.From(r); svcs != nil && svcs.Gateway != nil && svcs.Gateway.Config != nil {
		svcs.Gateway.Config.InvalidateOrganization(r, org.ID)
	}

	return web.RedirectRoute("ratelimits.index")
}

func Destroy(r *web.Request) *web.Response {
	org, member, err := middleware.ResolveActiveOrganization(r)
	if err != nil {
		return web.Fail(err)
	}
	if org == nil || member == nil || models.RoleRank(member.Role) < models.RoleRank(models.RoleAdmin) {
		return web.Abort(http.StatusForbidden)
	}

	rl, err := model.FromRoute[models.RateLimitRule](r, "rule")
	if err != nil {
		return web.Fail(err)
	}
	if rl.OrganizationID != org.ID {
		return web.Abort(http.StatusNotFound)
	}

	if err := model.Delete(r, &rl); err != nil {
		return web.Fail(err)
	}
	if svcs := services.From(r); svcs != nil && svcs.Gateway != nil && svcs.Gateway.Config != nil {
		svcs.Gateway.Config.InvalidateOrganization(r, org.ID)
	}
	return web.RedirectRoute("ratelimits.index")
}
