package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/dashboard"
	"app/handlers/projects"
	"app/handlers/registrations"
	"app/handlers/sessions"
	"app/handlers/settings"
	"app/handlers/tasks"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show).Name("home")

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)
		route.Get("/register", registrations.Create).Name("register")
		route.Post("/register", registrations.Store)
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy).Name("logout")

		route.Get("/dashboard", dashboard.Show).Name("dashboard")

		route.Get("/projects", projects.Index).Name("projects.index")
		route.Post("/projects", projects.Store).Name("projects.store")
		route.Patch("/projects/{project}", projects.Update).Name("projects.update")
		route.Delete("/projects/{project}", projects.Destroy).Name("projects.destroy")

		route.Post("/tasks", tasks.Store).Name("tasks.store")
		route.Patch("/tasks/{task}", tasks.Update).Name("tasks.update")
		route.Delete("/tasks/{task}", tasks.Destroy).Name("tasks.destroy")

		route.Get("/settings", settings.Edit).Name("settings.edit")
		route.Patch("/settings/profile", settings.UpdateProfile).Name("settings.profile.update")
		route.Put("/settings/password", settings.UpdatePassword).Name("settings.password.update")
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
