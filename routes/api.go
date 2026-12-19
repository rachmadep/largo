package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/api"
	"app/handlers/apidocs"
	"app/handlers/apitokens"
	"app/handlers/exports"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)
	route.Get("/health", api.Health).Without(middleware.Throttle{})
	route.Get("/openapi.json", apidocs.Spec).Without(middleware.Throttle{})
	route.Get("/docs", apidocs.Show).Without(middleware.Throttle{})

	route.Prefix("/v1").
		Middleware(auth.Via(apitokens.User), middleware.ThrottlePerMinute(120).WithBucket("api-v1")).
		Group(func(route *routing.Router) {
			readOnly := apitokens.RequireAbility{Ability: "read"}
			writeAccess := apitokens.RequireAbility{Ability: "write"}
			exportAccess := apitokens.RequireAbility{Ability: "exports"}

			route.Middleware(readOnly).Group(func(route *routing.Router) {
				route.Get("/me", api.Me)
				route.Get("/insights", api.Insights)
				route.Get("/projects", api.ProjectsIndex)
				route.Get("/projects/{project}", api.ProjectsShow)
				route.Get("/tasks", api.TasksIndex)
				route.Get("/tasks/{task}", api.TasksShow)
			})

			route.Middleware(writeAccess).Group(func(route *routing.Router) {
				route.Post("/projects", api.ProjectsStore)
				route.Patch("/projects/{project}", api.ProjectsUpdate)
				route.Delete("/projects/{project}", api.ProjectsDestroy)
				route.Post("/tasks", api.TasksStore)
				route.Patch("/tasks/{task}", api.TasksUpdate)
				route.Delete("/tasks/{task}", api.TasksDestroy)
			})

			route.Middleware(exportAccess).Group(func(route *routing.Router) {
				route.Post("/exports", exports.StoreAPI)
				route.Get("/exports/{export}", exports.Show)
			})
		})
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
