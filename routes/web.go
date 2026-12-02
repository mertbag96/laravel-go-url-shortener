package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/links"
	"app/handlers/linkstats"
	"app/middleware"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", links.Index).Name("links.index")
	route.Post("/links", links.Store).Name("links.store").Middleware(middleware.LowercaseSlug{})
	route.Get("/links/{link}/edit", links.Edit).Name("links.edit")
	route.Put("/links/{link}", links.Update).Name("links.update").Middleware(middleware.LowercaseSlug{})
	route.Delete("/links/{link}", links.Destroy).Name("links.destroy")
	route.Get("/links/{link}/stats", linkstats.Show).Name("links.stats")

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
