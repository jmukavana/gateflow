package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/analytics"
	"app/handlers/apidocs"
	"app/handlers/apikeyrotations"
	"app/handlers/apikeys"
	authhandler "app/handlers/auth"
	"app/handlers/clients"
	"app/handlers/dashboard"
	"app/handlers/invitationaccepts"
	"app/handlers/invitations"
	"app/handlers/members"
	"app/handlers/metrics"
	"app/handlers/notifications"
	"app/handlers/organizations"
	"app/handlers/orgswitches"
	"app/handlers/projects"
	"app/handlers/projectupstreams"
	"app/handlers/quotas"
	"app/handlers/ratelimits"
	"app/handlers/settings"
	"app/handlers/upstreamroutes"
	"app/handlers/webhooks"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)
	route.Get("/metrics", metrics.Show).Name("metrics")

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", authhandler.ShowLogin).Name("login")
		route.Post("/login", authhandler.Login)
		route.Get("/register", authhandler.ShowRegister).Name("register")
		route.Post("/register", authhandler.Register)
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", authhandler.Logout).Name("logout")
		route.Get("/dashboard", dashboard.Index).Name("dashboard")

		route.Get("/organizations", organizations.Index).Name("organizations.index")
		route.Post("/organizations", organizations.Store).Name("organizations.store")
		route.Get("/organizations/{organization}", organizations.Show).Name("organizations.show")
		route.Put("/organizations/{organization}", organizations.Update).Name("organizations.update")
		route.Delete("/organizations/{organization}", organizations.Destroy).Name("organizations.destroy")
		route.Post("/organizations/{organization}/switch", orgswitches.Store).Name("organizations.switch")

		route.Get("/organizations/{organization}/members", members.Index).Name("organizations.members.index")
		route.Patch("/organizations/{organization}/members/{member}", members.Update).Name("organizations.members.update")
		route.Delete("/organizations/{organization}/members/{member}", members.Destroy).Name("organizations.members.destroy")

		route.Post("/organizations/{organization}/invitations", invitations.Store).Name("organizations.invitations.store")
		route.Delete("/organizations/{organization}/invitations/{invitation}", invitations.Destroy).Name("organizations.invitations.destroy")

		route.Post("/invitations/{token}/accept", invitationaccepts.Store).Name("invitations.accept")

		route.Get("/projects", projects.Index).Name("projects.index")
		route.Post("/projects", projects.Store).Name("projects.store")
		route.Get("/projects/{project}", projects.Show).Name("projects.show")
		route.Get("/projects/{project}/docs", apidocs.Page).Name("projects.docs")
		route.Get("/projects/{project}/openapi.json", apidocs.Show).Name("projects.openapi")
		route.Put("/projects/{project}", projects.Update).Name("projects.update")
		route.Delete("/projects/{project}", projects.Destroy).Name("projects.destroy")

		route.Post("/projects/{project}/routes", upstreamroutes.Store).Name("projects.routes.store")
		route.Put("/projects/{project}/routes/{route}", upstreamroutes.Update).Name("projects.routes.update")
		route.Delete("/projects/{project}/routes/{route}", upstreamroutes.Destroy).Name("projects.routes.destroy")

		route.Post("/projects/{project}/upstreams", projectupstreams.Store).Name("projects.upstreams.store")
		route.Delete("/projects/{project}/upstreams/{upstream}", projectupstreams.Destroy).Name("projects.upstreams.destroy")

		route.Get("/api-keys", apikeys.Index).Name("apikeys.index")
		route.Post("/projects/{project}/api-keys", apikeys.Store).Name("projects.apikeys.store")
		route.Delete("/projects/{project}/api-keys/{apikey}", apikeys.Destroy).Name("projects.apikeys.destroy")
		route.Post("/projects/{project}/api-keys/{apikey}/rotate", apikeyrotations.Store).Name("projects.apikeys.rotate")

		route.Get("/rate-limits", ratelimits.Index).Name("ratelimits.index")
		route.Post("/rate-limits", ratelimits.Store).Name("ratelimits.store")
		route.Delete("/rate-limits/{rule}", ratelimits.Destroy).Name("ratelimits.destroy")

		route.Get("/analytics", analytics.Index).Name("analytics.index")

		route.Get("/webhooks", webhooks.Index).Name("webhooks.index")
		route.Post("/webhooks", webhooks.Store).Name("webhooks.store")
		route.Delete("/webhooks/{webhook}", webhooks.Destroy).Name("webhooks.destroy")
		route.Post("/webhooks/{webhook}/rotate", webhooks.RotateSecret).Name("webhooks.rotate")
		route.Post("/webhook-deliveries/{delivery}/retry", webhooks.RetryDelivery).Name("webhooks.deliveries.retry")

		route.Get("/quotas", quotas.Index).Name("quotas.index")
		route.Get("/notifications", notifications.Index).Name("notifications.index")
		route.Put("/notifications/preferences", notifications.UpdatePreferences).Name("notifications.preferences.update")
		route.Get("/docs", apidocs.Guide).Name("docs.index")
		route.Get("/settings", settings.Index).Name("settings.index")
		route.Put("/settings/plan", settings.UpdatePlan).Name("settings.plan.update")
		route.Post("/settings/tokens", settings.StoreToken).Name("settings.tokens.store")
		route.Delete("/settings/tokens/{token}", settings.DestroyToken).Name("settings.tokens.destroy")
		route.Get("/settings/audit-logs/export", settings.ExportAuditLogs).Name("settings.audit_logs.export")

		route.Post("/clients", clients.Store).Name("clients.store")
		route.Delete("/clients/{client}", clients.Destroy).Name("clients.destroy")
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
