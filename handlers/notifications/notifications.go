package notifications

import (
	"encoding/json"
	"errors"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/middleware"
	"app/models"
)

type UpdatePreferencesInput struct {
	EmailEnabled   bool  `json:"email_enabled"`
	WebhookEnabled bool  `json:"webhook_enabled"`
	Thresholds     []int `json:"thresholds"`
}

func Index(r *web.Request) *web.Response {
	org, _, err := middleware.ResolveActiveOrganization(r)
	if err != nil {
		return web.Fail(err)
	}
	if org == nil {
		return web.RedirectRoute("organizations.index")
	}

	logs, err := model.Query[models.NotificationLog]().
		Where("organization_id", "=", org.ID).
		OrderByDesc("id").
		Limit(50).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	pref, err := model.Query[models.NotificationPreference]().
		Where("organization_id", "=", org.ID).
		Where("user_id", "=", user.ID).
		First(r)
	if err != nil {
		defaultThresholds := "[50,80,90,100]"
		pref = models.NotificationPreference{
			OrganizationID: org.ID,
			UserID:         user.ID,
			EmailEnabled:   true,
			WebhookEnabled: true,
			Thresholds:     &defaultThresholds,
		}
	}

	return inertia.Render("Notifications/Index", inertia.Props{
		"organization": org,
		"logs":         logs,
		"preferences":  pref,
	})
}

func UpdatePreferences(r *web.Request) *web.Response {
	org, _, err := middleware.ResolveActiveOrganization(r)
	if err != nil {
		return web.Fail(err)
	}
	if org == nil {
		return web.RedirectRoute("organizations.index")
	}

	form, err := r.Bind[UpdatePreferencesInput]()
	if err != nil {
		return web.Fail(err)
	}
	if len(form.Thresholds) == 0 {
		form.Thresholds = []int{50, 80, 90, 100}
	}
	rawThresholds, _ := json.Marshal(form.Thresholds)
	tStr := string(rawThresholds)

	user := models.CurrentUser(r)
	pref, err := model.Query[models.NotificationPreference]().
		Where("organization_id", "=", org.ID).
		Where("user_id", "=", user.ID).
		First(r)
	if err != nil {
		var notFound *db.NotFoundError
		if !errors.As(err, &notFound) {
			return web.Fail(err)
		}
		pref = models.NotificationPreference{
			OrganizationID: org.ID,
			UserID:         user.ID,
			EmailEnabled:   form.EmailEnabled,
			WebhookEnabled: form.WebhookEnabled,
			Thresholds:     &tStr,
		}
		if err := model.Create(r, &pref); err != nil {
			return web.Fail(err)
		}
	} else {
		pref.EmailEnabled = form.EmailEnabled
		pref.WebhookEnabled = form.WebhookEnabled
		pref.Thresholds = &tStr
		if err := model.Save(r, &pref); err != nil {
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "toast", "Notification preferences saved.")
	return web.RedirectRoute("notifications.index")
}
