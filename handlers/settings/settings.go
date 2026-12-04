package settings

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"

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

	auditChain, _ := actions.VerifyAuditLogChain(r, org.ID)
	mgmtTokens, _ := model.Query[models.OrganizationToken]().
		Where("organization_id", "=", org.ID).
		OrderByDesc("id").
		Get(r)

	return inertia.Render("Settings/Index", inertia.Props{
		"organization":     org,
		"plans":            plans,
		"subscription":     activeSub,
		"auditChain":       auditChain,
		"managementTokens": mgmtTokens,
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

type StoreTokenInput struct {
	Name   string   `json:"name"`
	Scopes []string `json:"scopes"`
}

func (f *StoreTokenInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
	)
}

func StoreToken(r *web.Request) *web.Response {
	org, member, err := middleware.ResolveActiveOrganization(r)
	if err != nil {
		return web.Fail(err)
	}
	if org == nil || member == nil || models.RoleRank(member.Role) < models.RoleRank(models.RoleAdmin) {
		return web.Abort(http.StatusForbidden)
	}

	form, err := r.Validate[StoreTokenInput]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	_, rawToken, err := actions.CreateOrganizationToken(r, org.ID, user.ID, form.Name, form.Scopes, nil, r.IP(), config.From(r).App.Key)
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "created_mgmt_token", rawToken)
	return web.RedirectRoute("settings.index")
}

func DestroyToken(r *web.Request) *web.Response {
	org, member, err := middleware.ResolveActiveOrganization(r)
	if err != nil {
		return web.Fail(err)
	}
	if org == nil || member == nil || models.RoleRank(member.Role) < models.RoleRank(models.RoleAdmin) {
		return web.Abort(http.StatusForbidden)
	}

	tok, err := model.FromRoute[models.OrganizationToken](r, "token")
	if err != nil {
		return web.Fail(err)
	}
	if tok.OrganizationID != org.ID {
		return web.Abort(http.StatusNotFound)
	}

	user := models.CurrentUser(r)
	if err := actions.RevokeOrganizationToken(r, &tok, user.ID, r.IP()); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Management token revoked.")
	return web.RedirectRoute("settings.index")
}

// ExportAuditLogs streams the organization's hash-chained audit logs as NDJSON for SIEM ingestion
// alongside cryptographic chain integrity headers.
func ExportAuditLogs(r *web.Request) *web.Response {
	org, member, err := middleware.ResolveActiveOrganization(r)
	if err != nil {
		return web.Fail(err)
	}
	if org == nil || member == nil || models.RoleRank(member.Role) < models.RoleRank(models.RoleAdmin) {
		return web.Abort(http.StatusForbidden)
	}

	report, err := actions.VerifyAuditLogChain(r, org.ID)
	if err != nil {
		return web.Fail(err)
	}

	logs, err := model.Query[models.AuditLog]().
		Where("organization_id", "=", org.ID).
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.Stream(func(w io.Writer) error {
		enc := json.NewEncoder(w)
		for _, entry := range logs {
			if err := enc.Encode(entry); err != nil {
				return err
			}
		}
		return nil
	}).WithHeader("Content-Type", "application/x-ndjson; charset=utf-8").
		WithHeader("Content-Disposition", `attachment; filename="gateflow-audit-logs.ndjson"`).
		WithHeader("X-Audit-Chain-Valid", strconv.FormatBool(report.Valid)).
		WithHeader("X-Audit-Chain-Count", strconv.Itoa(report.Checked))
}
