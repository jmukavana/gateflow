package clients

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
)

type StoreClient struct {
	Name         string  `json:"name"`
	ContactEmail *string `json:"contact_email" transform:"lowercase"`
	ExternalRef  *string `json:"external_ref"`
}

func (f *StoreClient) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.ContactEmail, rule.Email, rule.Max(255)),
		rule.Field(&f.ExternalRef, rule.Max(255)),
	)
}

func Store(r *web.Request) *web.Response {
	org, member, err := middleware.ResolveActiveOrganization(r)
	if err != nil {
		return web.Fail(err)
	}
	if org == nil || member == nil || models.RoleRank(member.Role) < models.RoleRank(models.RoleDeveloper) {
		return web.Abort(http.StatusForbidden)
	}

	form, err := r.Validate[StoreClient]()
	if err != nil {
		return web.Fail(err)
	}

	c := models.APIKeyClient{
		UUID:           uuid.New(),
		OrganizationID: org.ID,
		Name:           form.Name,
		ContactEmail:   form.ContactEmail,
		ExternalRef:    form.ExternalRef,
	}
	if err := model.Create(r, &c); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "API client created.")
	return web.RedirectRoute("apikeys.index")
}

func Destroy(r *web.Request) *web.Response {
	org, member, err := middleware.ResolveActiveOrganization(r)
	if err != nil {
		return web.Fail(err)
	}
	if org == nil || member == nil || models.RoleRank(member.Role) < models.RoleRank(models.RoleAdmin) {
		return web.Abort(http.StatusForbidden)
	}

	c, err := model.FromRoute[models.APIKeyClient](r, "client")
	if err != nil {
		return web.Fail(err)
	}
	if c.OrganizationID != org.ID {
		return web.Abort(http.StatusNotFound)
	}

	if err := model.Delete(r, &c); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "API client deleted.")
	return web.RedirectRoute("apikeys.index")
}
