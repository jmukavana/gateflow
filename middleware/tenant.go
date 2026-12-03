package middleware

import (
	"net/http"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

const activeOrgSessionKey = "active_org_id"

func SetActiveOrganization(r *web.Request, orgID int64) {
	r.Session().Put(activeOrgSessionKey, orgID)
}

func ClearActiveOrganization(r *web.Request) {
	r.Session().Forget(activeOrgSessionKey)
}

func ResolveActiveOrganization(r *web.Request) (*models.Organization, *models.OrganizationMember, error) {
	user := models.CurrentUser(r)
	if user == nil {
		return nil, nil, nil
	}

	if rawID, ok := r.Session().Get(activeOrgSessionKey).(int64); ok && rawID > 0 {
		member, err := models.MembershipFor(r, rawID, user.ID)
		if err != nil {
			return nil, nil, err
		}
		if member != nil {
			org, err := model.Find[models.Organization](r, rawID)
			if err == nil {
				return &org, member, nil
			}
		}
		r.Session().Forget(activeOrgSessionKey)
	}

	memberships, err := model.Query[models.OrganizationMember]().
		Where("user_id", "=", user.ID).
		OrderBy("id").
		Limit(1).
		Get(r)
	if err != nil || len(memberships) == 0 {
		return nil, nil, err
	}

	org, err := model.Find[models.Organization](r, memberships[0].OrganizationID)
	if err != nil {
		return nil, nil, err
	}
	SetActiveOrganization(r, org.ID)
	return &org, &memberships[0], nil
}

func RequireOrganization(next web.Handler) web.Handler {
	return func(r *web.Request) *web.Response {
		org, _, err := ResolveActiveOrganization(r)
		if err != nil {
			return web.Fail(err)
		}
		if org == nil {
			return web.Abort(http.StatusForbidden)
		}
		return next(r)
	}
}
