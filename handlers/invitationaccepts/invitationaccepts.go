package invitationaccepts

import (
	"go.laravel.com/web"

	"app/actions"
	"app/middleware"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	token := r.PathValue("token")
	user := models.CurrentUser(r)

	org, err := actions.AcceptInvitation(r, user, token, r.IP())
	if err != nil {
		return web.Fail(err)
	}

	middleware.SetActiveOrganization(r, org.ID)
	return web.RedirectRoute("organizations.show", "organization", org.ID)
}
