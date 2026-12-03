package members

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

type UpdateMemberRole struct {
	Role string `json:"role"`
}

func (f *UpdateMemberRole) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Role, rule.Required, rule.In(models.RoleOwner, models.RoleAdmin, models.RoleDeveloper, models.RoleViewer)),
	)
}

func Index(r *web.Request) *web.Response {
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

	return inertia.Render("Members/Index", inertia.Props{
		"organization": org,
		"members":      members,
	})
}

func Update(r *web.Request) *web.Response {
	org, err := model.FromRoute[models.Organization](r, "organization")
	if err != nil {
		return web.Fail(err)
	}
	target, err := model.FromRoute[models.OrganizationMember](r, "member")
	if err != nil {
		return web.Fail(err)
	}
	if target.OrganizationID != org.ID {
		return web.Abort(http.StatusNotFound)
	}

	form, err := r.Validate[UpdateMemberRole]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.AssignMemberRole(r, &org, &target, form.Role)); err != nil {
		return web.Fail(err)
	}

	if target.Role == models.RoleOwner && form.Role != models.RoleOwner {
		ownerCount, err := model.Query[models.OrganizationMember]().
			Where("organization_id", "=", org.ID).
			Where("role", "=", models.RoleOwner).
			Count(r)
		if err != nil {
			return web.Fail(err)
		}
		if ownerCount <= 1 {
			return web.Abortf(http.StatusUnprocessableEntity, "Cannot demote the last organization owner.")
		}
	}

	target.Role = form.Role
	if err := model.Save(r, &target); err != nil {
		return web.Fail(err)
	}

	actor := models.CurrentUser(r)
	_ = actions.RecordAuditLog(r, &org.ID, &actor.ID, "member.role_updated", "organization_member", string(rune(target.ID)), map[string]any{"target_user_id": target.UserID, "role": form.Role}, r.IP())

	return web.RedirectRoute("organizations.show", "organization", org.ID)
}

func Destroy(r *web.Request) *web.Response {
	org, err := model.FromRoute[models.Organization](r, "organization")
	if err != nil {
		return web.Fail(err)
	}
	target, err := model.FromRoute[models.OrganizationMember](r, "member")
	if err != nil {
		return web.Fail(err)
	}
	if target.OrganizationID != org.ID {
		return web.Abort(http.StatusNotFound)
	}

	if err := auth.Authorize(r, models.RemoveOrganizationMember(r, &org, &target)); err != nil {
		return web.Fail(err)
	}

	if target.Role == models.RoleOwner {
		ownerCount, err := model.Query[models.OrganizationMember]().
			Where("organization_id", "=", org.ID).
			Where("role", "=", models.RoleOwner).
			Count(r)
		if err != nil {
			return web.Fail(err)
		}
		if ownerCount <= 1 {
			return web.Abortf(http.StatusUnprocessableEntity, "Cannot remove the last organization owner.")
		}
	}

	if err := model.Delete(r, &target); err != nil {
		return web.Fail(err)
	}

	actor := models.CurrentUser(r)
	_ = actions.RecordAuditLog(r, &org.ID, &actor.ID, "member.removed", "organization_member", "", map[string]any{"target_user_id": target.UserID}, r.IP())

	return web.RedirectRoute("organizations.show", "organization", org.ID)
}
