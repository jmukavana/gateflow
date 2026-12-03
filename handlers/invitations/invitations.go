package invitations

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type StoreInvitation struct {
	Email string `json:"email" transform:"lowercase"`
	Role  string `json:"role"`
}

func (f *StoreInvitation) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.Role, rule.Required, rule.In(models.RoleAdmin, models.RoleDeveloper, models.RoleViewer)),
	)
}

func Store(r *web.Request) *web.Response {
	org, err := model.FromRoute[models.Organization](r, "organization")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ManageOrganizationMembers(r, &org)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StoreInvitation]()
	if err != nil {
		return web.Fail(err)
	}

	actor := models.CurrentUser(r)
	actorMember, err := models.MembershipFor(r, org.ID, actor.ID)
	if err != nil || actorMember == nil {
		return web.Abort(http.StatusNotFound)
	}
	if actorMember.Role == models.RoleAdmin && models.RoleRank(form.Role) >= models.RoleRank(models.RoleAdmin) {
		return web.Abortf(http.StatusForbidden, "Admins can only invite developers or viewers.")
	}

	_, rawToken, err := actions.CreateInvitation(r, &org, actor, form.Email, form.Role, r.IP())
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "invitation_token", rawToken)
	return web.RedirectRoute("organizations.show", "organization", org.ID)
}

func Destroy(r *web.Request) *web.Response {
	org, err := model.FromRoute[models.Organization](r, "organization")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ManageOrganizationMembers(r, &org)); err != nil {
		return web.Fail(err)
	}

	inv, err := model.FromRoute[models.Invitation](r, "invitation")
	if err != nil {
		return web.Fail(err)
	}
	if inv.OrganizationID != org.ID {
		return web.Abort(http.StatusNotFound)
	}

	if err := model.Delete(r, &inv); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("organizations.show", "organization", org.ID)
}
