package webhooks

import (
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/jobs"
	"app/middleware"
	"app/models"
)

type StoreWebhook struct {
	ProjectID   *int64   `json:"project_id"`
	URL         string   `json:"url"`
	Description *string  `json:"description"`
	Events      []string `json:"events"`
}

func (f *StoreWebhook) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.URL, rule.Required, rule.URL, rule.Max(512)),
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

	endpoints, err := model.Query[models.WebhookEndpoint]().
		Where("organization_id", "=", org.ID).
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	var endpointIDs []int64
	for _, ep := range endpoints {
		endpointIDs = append(endpointIDs, ep.ID)
	}

	var deliveries []models.WebhookDelivery
	if len(endpointIDs) > 0 {
		deliveries, _ = model.Query[models.WebhookDelivery]().
			WhereIn("webhook_endpoint_id", endpointIDs).
			OrderByDesc("id").
			Limit(50).
			Get(r)
	}

	projects, _ := model.Query[models.Project]().
		Where("organization_id", "=", org.ID).
		OrderBy("name").
		Get(r)

	return inertia.Render("Webhooks/Index", inertia.Props{
		"organization": org,
		"endpoints":    endpoints,
		"deliveries":   deliveries,
		"projects":     projects,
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

	form, err := r.Validate[StoreWebhook]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	_, rawSecret, err := actions.CreateWebhookEndpoint(r, org.ID, form.ProjectID, form.URL, form.Description, form.Events, user.ID, r.IP())
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "created_webhook_secret", rawSecret)
	return web.RedirectRoute("webhooks.index")
}

func Destroy(r *web.Request) *web.Response {
	org, member, err := middleware.ResolveActiveOrganization(r)
	if err != nil {
		return web.Fail(err)
	}
	if org == nil || member == nil || models.RoleRank(member.Role) < models.RoleRank(models.RoleAdmin) {
		return web.Abort(http.StatusForbidden)
	}

	ep, err := model.FromRoute[models.WebhookEndpoint](r, "webhook")
	if err != nil {
		return web.Fail(err)
	}
	if ep.OrganizationID != org.ID {
		return web.Abort(http.StatusNotFound)
	}

	if err := model.Delete(r, &ep); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("webhooks.index")
}

func RotateSecret(r *web.Request) *web.Response {
	org, member, err := middleware.ResolveActiveOrganization(r)
	if err != nil {
		return web.Fail(err)
	}
	if org == nil || member == nil || models.RoleRank(member.Role) < models.RoleRank(models.RoleAdmin) {
		return web.Abort(http.StatusForbidden)
	}

	ep, err := model.FromRoute[models.WebhookEndpoint](r, "webhook")
	if err != nil {
		return web.Fail(err)
	}
	if ep.OrganizationID != org.ID {
		return web.Abort(http.StatusNotFound)
	}

	user := models.CurrentUser(r)
	rawSecret, err := actions.RotateWebhookSecret(r, &ep, user.ID, r.IP())
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "created_webhook_secret", rawSecret)
	return web.RedirectRoute("webhooks.index")
}

func RetryDelivery(r *web.Request) *web.Response {
	org, member, err := middleware.ResolveActiveOrganization(r)
	if err != nil {
		return web.Fail(err)
	}
	if org == nil || member == nil || models.RoleRank(member.Role) < models.RoleRank(models.RoleAdmin) {
		return web.Abort(http.StatusForbidden)
	}

	del, err := model.FromRoute[models.WebhookDelivery](r, "delivery")
	if err != nil {
		return web.Fail(err)
	}
	ep, err := model.Find[models.WebhookEndpoint](r, del.WebhookEndpointID)
	if err != nil || ep.OrganizationID != org.ID {
		return web.Abort(http.StatusNotFound)
	}

	del.Status = "pending"
	_ = model.Save(r, &del)
	_, _ = queue.Dispatch(r, jobs.DeliverWebhook{DeliveryID: del.ID})

	return web.RedirectRoute("webhooks.index")
}
