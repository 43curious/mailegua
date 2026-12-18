package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/api"
	"app/handlers/apitokens"
	"app/handlers/mcp"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)
	route.Get("/operations", api.Catalogue)

	route.Middleware(auth.Via(apitokens.User)).Group(func(route *routing.Router) {
		route.Post("/mcp", mcp.Store)
		route.Get("/mcp", mcp.Show)

		api.Register(route)
	})
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version, "app": "maileguak"})
}
