package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/apitokens"
	"app/handlers/checkouts"
	"app/handlers/desk"
	"app/handlers/home"
	"app/handlers/imports"
	"app/handlers/items"
	"app/handlers/labels"
	"app/handlers/managedspaces"
	"app/handlers/material"
	"app/handlers/moduleassignments"
	"app/handlers/modules"
	"app/handlers/notifications"
	"app/handlers/preparations"
	"app/handlers/products"
	"app/handlers/reservations"
	"app/handlers/returns"
	"app/handlers/reviews"
	"app/handlers/sessions"
	"app/handlers/spaces"
	"app/handlers/statistics"
	"app/handlers/swaps"
	"app/handlers/users"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/", home.Index).Name("dashboard")
		route.Post("/logout", sessions.Destroy).Name("logout")

		route.Get("/material", material.Index).Name("material.index")
		route.Post("/material/reservations", material.Store).Name("material.store")

		route.Get("/spaces", spaces.Index).Name("spaces.index")
		route.Post("/spaces/reservations", spaces.Store).Name("spaces.store")

		route.Resource("reservations", routing.Resource{
			Index:   reservations.Index,
			Show:    reservations.Show,
			Update:  reservations.Update,
			Destroy: reservations.Destroy,
		})

		route.Get("/notifications", notifications.Index).Name("notifications.index")
		route.Post("/notifications/read", notifications.Store).Name("notifications.read")

		route.Get("/profile", apitokens.Show).Name("profile.show")
		route.Post("/profile/token", apitokens.Store).Name("profile.token.store")
		route.Delete("/profile/token", apitokens.Destroy).Name("profile.token.destroy")

		route.Prefix("/admin").Name("admin.").Group(func(route *routing.Router) {
			route.Get("/", statistics.Index).Name("dashboard")

			route.Post("/reviews/{reservation}", reviews.Store).Name("reviews.store")

			route.Post("/module-assignments", moduleassignments.Store).Name("module-assignments.store")

			route.Resource("modules", routing.Resource{
				Index:  modules.Index,
				Store:  modules.Store,
				Update: modules.Update,
			})

			route.Get("/desk", desk.Show).Name("desk.show")
			route.Post("/desk/{reservation}/checkout", checkouts.Store).Name("checkouts.store")
			route.Get("/desk/{reservation}/returns", returns.Index).Name("returns.index")
			route.Post("/desk/{reservation}/returns", returns.Store).Name("returns.store")
			route.Post("/desk/{reservation}/swaps", swaps.Store).Name("swaps.store")
			route.Post("/desk/{reservation}/preparations", preparations.Store).Name("preparations.store")

			route.Resource("products", routing.Resource{
				Index:   products.Index,
				Store:   products.Store,
				Edit:    products.Edit,
				Update:  products.Update,
				Destroy: products.Destroy,
			})
			route.Resource("items", routing.Resource{
				Store:   items.Store,
				Update:  items.Update,
				Destroy: items.Destroy,
			})
			route.Post("/imports", imports.Store).Name("imports.store")
			route.Get("/labels", labels.Index).Name("labels.index")

			route.Resource("spaces", routing.Resource{
				Index:  managedspaces.Index,
				Store:  managedspaces.Store,
				Update: managedspaces.Update,
			})

			route.Resource("users", routing.Resource{
				Index:   users.Index,
				Store:   users.Store,
				Update:  users.Update,
				Destroy: users.Destroy,
			})
		})
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
