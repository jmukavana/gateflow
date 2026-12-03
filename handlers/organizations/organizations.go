package organizations

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/middleware"
	"app/models"
)

type StoreOrganization struct {
	Name         string  `json:"name"`
	BillingEmail *string `json:"billing_email" transform:"lowercase"`
}

func (f *StoreOrganization) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.BillingEmail, rule.Email, rule.Max(255)),
	)
}

type UpdateOrganization struct {
	Name         string  `json:"name"`
	BillingEmail *string `json:"billing_email" transform:"lowercase"`
}

func (f *UpdateOrganization) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.BillingEmail, rule.Email, rule.Max(255)),
	)
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	memberships, err := model.Query[models.OrganizationMember]().
		Where("user_id", "=", user.ID).
		With("organization").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	orgs := make([]models.Organization, 0, len(memberships))
	for _, m := range memberships {
		if m.Organization != nil {
			orgs = append(orgs, *m.Organization)
		}
	}

	return inertia.Render("Organizations/Index", inertia.Props{
		"organizations": orgs,
		"memberships":   memberships,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreOrganization]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	org, err := actions.CreateOrganization(r, user, form.Name, form.BillingEmail, r.IP())
	if err != nil {
		return web.Fail(err)
	}

	middleware.SetActiveOrganization(r, org.ID)
	return web.RedirectRoute("organizations.show", "organization", org.ID)
}

func Show(r *web.Request) *web.Response {
	org, err := model.FromRoute[models.Organization](r, "organization")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ViewOrganization(r, &org)); err != nil {
		return web.Fail(err)
	}

	members, err := model.Query[models.OrganizationMember]().
		Where("organization_id", "=", org.ID).
		With("user").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	invitations, err := model.Query[models.Invitation]().
		Where("organization_id", "=", org.ID).
		WhereNull("accepted_at").
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Organizations/Show", inertia.Props{
		"organization": org,
		"members":      members,
		"invitations":  invitations,
	})
}

func Update(r *web.Request) *web.Response {
	org, err := model.FromRoute[models.Organization](r, "organization")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.UpdateOrganization(r, &org)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateOrganization]()
	if err != nil {
		return web.Fail(err)
	}

	org.Name = form.Name
	org.BillingEmail = form.BillingEmail
	if err := model.Save(r, &org); err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	_ = actions.RecordAuditLog(r, &org.ID, &user.ID, "organization.updated", "organization", org.UUID.String(), map[string]any{"name": org.Name}, r.IP())

	return web.RedirectRoute("organizations.show", "organization", org.ID)
}

func Destroy(r *web.Request) *web.Response {
	org, err := model.FromRoute[models.Organization](r, "organization")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.DeleteOrganization(r, &org)); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &org); err != nil {
		return web.Fail(err)
	}

	middleware.ClearActiveOrganization(r)
	return web.RedirectRoute("organizations.index")
}
