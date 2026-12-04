package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/products"
	"app/handlers/salessummaries"
	"app/handlers/tokens"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)
	route.Post("/login", tokens.Store)

	protected := route.Middleware(auth.Via(tokens.User))
	protected.Get("/products", products.Index)
	protected.Get("/reports/sales-summary", salessummaries.Store)
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
