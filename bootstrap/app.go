package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/middleware"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Web.Append(auth.Session[models.User]{})

			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "Error",
			})
		},
		Views: resources.Views,

		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}

func share(r *web.Request) (inertia.Props, error) {
	props := inertia.Props{
		"name":   config.From(r).App.Name,
		"status": r.Session().Get("status"),
	}
	if user := models.CurrentUser(r); user != nil {
		props["auth"] = map[string]any{"user": user}
		if org, member, err := middleware.ResolveActiveOrganization(r); err == nil && org != nil {
			props["currentOrganization"] = org
			props["currentRole"] = member.Role
		}
		if memberships, err := model.Query[models.OrganizationMember]().
			Where("user_id", "=", user.ID).
			With("organization").
			OrderBy("id").
			Get(r); err == nil {
			orgs := make([]models.Organization, 0, len(memberships))
			for _, m := range memberships {
				if m.Organization != nil {
					orgs = append(orgs, *m.Organization)
				}
			}
			props["userOrganizations"] = orgs
		}
	}
	return props, nil
}
