package apikeyrotations

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type RotateInput struct {
	RevokeOld bool `json:"revoke_old"`
}

func Store(r *web.Request) *web.Response {
	project, err := model.FromRoute[models.Project](r, "project")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ManageProject(r, &project)); err != nil {
		return web.Fail(err)
	}

	key, err := model.FromRoute[models.APIKey](r, "apikey")
	if err != nil {
		return web.Fail(err)
	}
	if key.ProjectID != project.ID {
		return web.Abort(http.StatusNotFound)
	}

	form, _ := r.Bind[RotateInput]()
	user := models.CurrentUser(r)
	pepper := config.From(r).App.Key

	_, rawFullKey, err := actions.RotateAPIKey(r, &key, form.RevokeOld, user.ID, r.IP(), pepper)
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "created_api_key", rawFullKey)
	return web.RedirectRoute("projects.show", "project", project.ID)
}
