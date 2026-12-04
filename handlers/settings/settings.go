package settings

import (
	"net/http"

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

type UpdatePlanInput struct {
	PlanID int64 `json:"plan_id"`
}

func (f *UpdatePlanInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.PlanID, rule.Required, rule.Min(1)),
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

	_ = actions.EnsureDefaultPlans(r)
	plans, _ := model.Query[models.Plan]().OrderBy("id").Get(r)

	var activeSub *models.Subscription
	if sub, err := model.Query[models.Subscription]().
		Where("organization_id", "=", org.ID).
		Where("status", "=", "active").
		With("plan").
		OrderByDesc("id").
		First(r); err == nil {
		activeSub = &sub
	}

	return inertia.Render("Settings/Index", inertia.Props{
		"organization": org,
		"plans":        plans,
		"subscription": activeSub,
	})
}

func UpdatePlan(r *web.Request) *web.Response {
	org, member, err := middleware.ResolveActiveOrganization(r)
	if err != nil {
		return web.Fail(err)
	}
	if org == nil || member == nil || member.Role != models.RoleOwner {
		return web.Abort(http.StatusForbidden)
	}

	form, err := r.Validate[UpdatePlanInput]()
	if err != nil {
		return web.Fail(err)
	}

	plan, err := model.Find[models.Plan](r, form.PlanID)
	if err != nil {
		return web.Fail(err)
	}

	if _, err := services.From(r).Billing.AssignPlan(r, org, &plan); err != nil {
		return web.Fail(err)
	}
	if svcs := services.From(r); svcs != nil && svcs.Gateway != nil && svcs.Gateway.Config != nil {
		svcs.Gateway.Config.InvalidateOrganization(r, org.ID)
	}

	user := models.CurrentUser(r)
	_ = actions.RecordAuditLog(r, &org.ID, &user.ID, "subscription.plan_updated", "subscription", plan.Slug, map[string]any{"plan": plan.Name}, r.IP())
	inertia.Flash(r, "toast", "Subscription plan updated to "+plan.Name+".")
	return web.RedirectRoute("settings.index")
}
