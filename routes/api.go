package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/accesstokens"
	"app/handlers/mcp"
)

// API registers the JSON routes under /api.
func API(route *routing.Router, _ *config.Config) {
	route.Get("/version", version)
	route.Middleware(auth.Via(accesstokens.User)).Handle("/mcp", mcp.Handler())
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
