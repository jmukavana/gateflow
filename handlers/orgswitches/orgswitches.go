package orgswitches

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/middleware"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	org, err := model.FromRoute[models.Organization](r, "organization")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ViewOrganization(r, &org)); err != nil {
		return web.Fail(err)
	}

	middleware.SetActiveOrganization(r, org.ID)
	return web.RedirectRoute("organizations.show", "organization", org.ID)
}
