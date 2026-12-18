package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/attachments"
	"app/handlers/comments"
	"app/handlers/dashboard"
	"app/handlers/insights"
	"app/handlers/notificationreads"
	"app/handlers/notifications"
	"app/handlers/projectmembers"
	"app/handlers/projects"
	"app/handlers/registrations"
	"app/handlers/reminderchecks"
	"app/handlers/search"
	"app/handlers/sessions"
	"app/handlers/settings"
	"app/handlers/subtasks"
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
		route.Get("/insights", insights.Show).Name("insights.index")
		route.Get("/search", search.Index).Name("search.index")

		route.Get("/projects", projects.Index).Name("projects.index")
		route.Post("/projects", projects.Store).Name("projects.store")
		route.Patch("/projects/{project}", projects.Update).Name("projects.update")
		route.Delete("/projects/{project}", projects.Destroy).Name("projects.destroy")
		route.Post("/projects/{project}/members", projectmembers.Store).Name("projects.members.store")
		route.Patch("/projects/{project}/members/{member}", projectmembers.Update).Name("projects.members.update")
		route.Delete("/projects/{project}/members/{member}", projectmembers.Destroy).Name("projects.members.destroy")

		route.Post("/tasks", tasks.Store).Name("tasks.store")
		route.Patch("/tasks/{task}", tasks.Update).Name("tasks.update")
		route.Delete("/tasks/{task}", tasks.Destroy).Name("tasks.destroy")

		route.Post("/tasks/{task}/subtasks", subtasks.Store).Name("tasks.subtasks.store")
		route.Patch("/tasks/{task}/subtasks/{subtask}", subtasks.Update).Name("tasks.subtasks.update")
		route.Delete("/tasks/{task}/subtasks/{subtask}", subtasks.Destroy).Name("tasks.subtasks.destroy")

		route.Post("/tasks/{task}/comments", comments.Store).Name("tasks.comments.store")
		route.Delete("/tasks/{task}/comments/{comment}", comments.Destroy).Name("tasks.comments.destroy")

		route.Post("/tasks/{task}/attachments", attachments.Store).Name("tasks.attachments.store")
		route.Get("/tasks/{task}/attachments/{attachment}", attachments.Show).Name("tasks.attachments.show")
		route.Delete("/tasks/{task}/attachments/{attachment}", attachments.Destroy).Name("tasks.attachments.destroy")

		route.Get("/settings", settings.Edit).Name("settings.edit")
		route.Patch("/settings/profile", settings.UpdateProfile).Name("settings.profile.update")
		route.Put("/settings/password", settings.UpdatePassword).Name("settings.password.update")

		route.Patch("/notifications/{notification}", notifications.Update).Name("notifications.update")
		route.Delete("/notifications/{notification}", notifications.Destroy).Name("notifications.destroy")
		route.Post("/notifications/read-all", notificationreads.Store).Name("notifications.read_all")
		route.Post("/reminders/check", reminderchecks.Store).Name("reminders.check")
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
