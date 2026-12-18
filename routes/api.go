package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/posts"
	"app/handlers/users"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)
	route.Get("/posts", posts.Index).Name("posts.index")
	route.Post("/posts", posts.Store).Name("posts.store")
	route.Delete("/posts/{post}", posts.Destroy).Name("posts.delete")
	route.Patch("/posts/{post}", posts.Update).Name("posts.update")
	route.Get("/users", users.Index).Name("users.index")
	route.Post("/users", users.Store).Name("users.store")
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
