// Package routes declares the HTTP routes and broadcast channels.
package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/accesstokens"
	"app/handlers/coauthors"
	"app/handlers/comments"
	"app/handlers/deactivations"
	"app/handlers/documents"
	"app/handlers/revisions"
	"app/handlers/sessions"
	"app/handlers/users"
)

// Web registers the browser routes.
func Web(route *routing.Router, _ *config.Config) {
	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/", func(*web.Request) *web.Response {
			return web.RedirectRoute("documents.index")
		}).Name("home")
		route.Post("/logout", sessions.Destroy).Name("logout")

		route.Resource("documents", routing.Resource{
			Index:   documents.Index,
			Create:  documents.Create,
			Store:   documents.Store,
			Show:    documents.Show,
			Edit:    documents.Edit,
			Update:  documents.Update,
			Destroy: documents.Destroy,
		})

		route.Get("/documents/{document}/revisions", revisions.Index).Name("documents.revisions")
		route.Post("/documents/{document}/comments", comments.Store).Name("documents.comments.store")
		route.Put("/comments/{comment}", comments.Update).Name("comments.update")
		route.Delete("/comments/{comment}", comments.Destroy).Name("comments.destroy")
		route.Post("/documents/{document}/co-authors", coauthors.Store).Name("documents.co-authors.store")
		route.Delete("/documents/{document}/co-authors/{user}", coauthors.Destroy).Name("documents.co-authors.destroy")

		route.Get("/access-tokens", accesstokens.Index).Name("access-tokens.index")
		route.Post("/access-tokens", accesstokens.Store)
		route.Delete("/access-tokens/{token}", accesstokens.Destroy).Name("access-tokens.destroy")

		route.Get("/users", users.Index).Name("users.index")
		route.Post("/users", users.Store).Name("users.store")
		route.Post("/users/{user}/deactivation", deactivations.Store).Name("users.deactivate")
		route.Delete("/users/{user}/deactivation", deactivations.Destroy).Name("users.reactivate")
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
