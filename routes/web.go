package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/adminusers"
	"app/handlers/corrections"
	"app/handlers/dashboard"
	"app/handlers/devlogins"
	"app/handlers/gamemaster"
	"app/handlers/impersonations"
	"app/handlers/invitationacceptances"
	"app/handlers/invitations"
	"app/handlers/player"
	"app/handlers/reports"
	"app/handlers/sessions"
	"app/handlers/submissions"
	"app/handlers/turns"
	"app/handlers/welcome"
	"app/handlers/worldmap"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show).Name("home")

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)

		route.Get("/invitations/{token}", invitationacceptances.Show).Name("invitations.accept")
		route.Post("/invitations/{token}", invitationacceptances.Store)
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy).Name("logout")
		route.Get("/dashboard", dashboard.Show).Name("dashboard")
		route.Get("/player", player.Show).Name("player")
		route.Get("/player/submissions", submissions.Index).Name("submissions.index")
		route.Post("/player/designs", submissions.Store).Name("designs.store")
		route.Delete("/player/designs/{design}", submissions.Destroy).Name("designs.destroy")
		route.Put("/player/orders/{player}", submissions.Update).Name("orders.update")
		route.Get("/player/reports", reports.Index).Name("reports.index")

		route.Get("/gamemaster", gamemaster.Show).Name("gamemaster")
		route.Get("/gamemaster/map", worldmap.Show).Name("worldmap.show")
		route.Get("/gamemaster/corrections", corrections.Index).Name("corrections.index")
		route.Post("/gamemaster/corrections", corrections.Store).Name("corrections.store")
		route.Delete("/gamemaster/corrections/{correction}", corrections.Destroy).Name("corrections.destroy")
		route.Post("/gamemaster/turns/{turn}/run", turns.Store).Name("turns.store")
		route.Delete("/gamemaster/turns/{turn}/run", turns.Destroy).Name("turns.destroy")
		route.Post("/gamemaster/turns/{turn}/release", turns.Update).Name("turns.update")

		route.Delete("/impersonation", impersonations.Destroy).Name("impersonation.destroy")

		route.Get("/admin/users", adminusers.Index).Name("admin.users.index")
		route.Patch("/admin/users/{user}", adminusers.Update).Name("admin.users.update")
		route.Post("/admin/users/{user}/impersonation", impersonations.Store).Name("admin.users.impersonation.store")

		route.Get("/admin/invitations", invitations.Index).Name("admin.invitations.index")
		route.Post("/admin/invitations", invitations.Store).Name("admin.invitations.store")
		route.Delete("/admin/invitations/{invitation}", invitations.Destroy).Name("admin.invitations.destroy")
	})

	if cfg.App.Env == config.Local {
		route.Get("/dev/login/{user}", devlogins.Store).Name("dev.login")
	}

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
