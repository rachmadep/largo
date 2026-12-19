package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/activesessions"
	"app/handlers/apitokens"
	"app/handlers/attachments"
	"app/handlers/automations"
	"app/handlers/comments"
	"app/handlers/dashboard"
	"app/handlers/exports"
	"app/handlers/featureflags"
	"app/handlers/insights"
	"app/handlers/labels"
	"app/handlers/notificationreads"
	"app/handlers/notifications"
	"app/handlers/passwords"
	"app/handlers/projectinvitations"
	"app/handlers/projectmembers"
	"app/handlers/projects"
	"app/handlers/registrations"
	"app/handlers/reminderchecks"
	"app/handlers/search"
	"app/handlers/sessions"
	"app/handlers/settings"
	"app/handlers/sociallogin"
	"app/handlers/subtasks"
	"app/handlers/taskbatches"
	"app/handlers/tasks"
	"app/handlers/templates"
	"app/handlers/timeentries"
	"app/handlers/verification"
	"app/handlers/webhooks"
	"app/handlers/welcome"
	"app/handlers/workspaces"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show).Name("home")
	route.Get("/invitations/{token}", projectinvitations.Show).Name("invitations.show")
	route.Get("/auth/{provider}/redirect", sociallogin.Redirect).Name("social.redirect")
	route.Get("/auth/{provider}/callback", sociallogin.Callback).Name("social.callback")

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)
		route.Get("/register", registrations.Create).Name("register")
		route.Post("/register", registrations.Store).
			Middleware(middleware.ThrottlePerMinute(10).WithBucket("register"))
		route.Get("/forgot-password", passwords.Create).Name("password.request")
		route.Post("/forgot-password", passwords.Store).
			Middleware(middleware.ThrottlePerMinute(5).WithBucket("password-forgot"))
		route.Get("/reset-password/{token}", passwords.Edit).Name("password.reset")
		route.Post("/reset-password", passwords.Update).
			Middleware(middleware.ThrottlePerMinute(5).WithBucket("password-reset"))
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy).Name("logout")

		route.Get("/email/verify", verification.Notice).Name("verification.notice")
		route.Post("/email/verification-notification", verification.Store).Name("verification.send").
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("verification-resend"))
		route.Get("/email/verify/{id}/{hash}", verification.Verify).Name("verification.verify").
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("verification-verify"))

		route.Post("/invitations/{token}/accept", projectinvitations.Accept).Name("invitations.accept")

		route.Get("/dashboard", dashboard.Show).Name("dashboard")
		route.Get("/insights", insights.Show).Name("insights.index")
		route.Get("/workspaces", workspaces.Index).Name("workspaces.index")
		route.Post("/workspaces", workspaces.Store).Name("workspaces.store")
		route.Post("/workspaces/switch", workspaces.Switch).Name("workspaces.switch")
		route.Patch("/workspaces/{workspace}", workspaces.Update).Name("workspaces.update")
		route.Delete("/workspaces/{workspace}", workspaces.Destroy).Name("workspaces.destroy")
		route.Post("/workspaces/{workspace}/members", workspaces.AddMember).Name("workspaces.members.store")
		route.Patch("/workspaces/{workspace}/members/{member}", workspaces.UpdateMember).Name("workspaces.members.update")
		route.Delete("/workspaces/{workspace}/members/{member}", workspaces.RemoveMember).Name("workspaces.members.destroy")
		route.Get("/automations", automations.Index).Name("automations.index")
		route.Get("/templates", templates.Index).Name("templates.index")
		route.Post("/templates", templates.Store).Name("templates.store")
		route.Delete("/templates/{template}", templates.Destroy).Name("templates.destroy")
		route.Post("/templates/{template}/apply", templates.Apply).Name("templates.apply")
		route.Get("/webhooks", webhooks.Index).Name("webhooks.index")
		route.Post("/projects/{project}/webhooks", webhooks.Store).Name("projects.webhooks.store")
		route.Patch("/projects/{project}/webhooks/{webhook}", webhooks.Update).Name("projects.webhooks.update")
		route.Delete("/projects/{project}/webhooks/{webhook}", webhooks.Destroy).Name("projects.webhooks.destroy")
		route.Post("/projects/{project}/webhooks/{webhook}/test", webhooks.TestPing).Name("projects.webhooks.test")
		route.Post("/exports", exports.Store).Name("exports.store")
		route.Get("/exports/{export}", exports.Show).Name("exports.show")
		route.Post("/projects/{project}/rollover", automations.StartRollover).Name("projects.rollover.store")
		route.Post("/automations/runs/{run}/retry", automations.RetryRun).Name("automations.runs.retry")
		route.Post("/automations/runs/{run}/cancel", automations.CancelRun).Name("automations.runs.cancel")
		route.Get("/search", search.Index).Name("search.index")

		route.Get("/projects", projects.Index).Name("projects.index")
		route.Post("/projects", projects.Store).Name("projects.store")
		route.Patch("/projects/{project}", projects.Update).Name("projects.update")
		route.Delete("/projects/{project}", projects.Destroy).Name("projects.destroy")
		route.Post("/projects/{project}/members", projectmembers.Store).Name("projects.members.store")
		route.Patch("/projects/{project}/members/{member}", projectmembers.Update).Name("projects.members.update")
		route.Delete("/projects/{project}/members/{member}", projectmembers.Destroy).Name("projects.members.destroy")
		route.Delete("/projects/{project}/invitations/{invitation}", projectinvitations.Destroy).Name("projects.invitations.destroy")
		route.Post("/projects/{project}/labels", labels.Store).Name("projects.labels.store")
		route.Patch("/projects/{project}/labels/{label}", labels.Update).Name("projects.labels.update")
		route.Delete("/projects/{project}/labels/{label}", labels.Destroy).Name("projects.labels.destroy")

		route.Post("/tasks/bulk", taskbatches.Store).Name("tasks.bulk")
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

		route.Post("/tasks/{task}/timer/start", timeentries.Start).Name("tasks.timer.start")
		route.Post("/tasks/{task}/timer/stop", timeentries.Stop).Name("tasks.timer.stop")
		route.Post("/tasks/{task}/time-entries", timeentries.Store).Name("tasks.time_entries.store")
		route.Delete("/tasks/{task}/time-entries/{entry}", timeentries.Destroy).Name("tasks.time_entries.destroy")

		route.Get("/settings", settings.Edit).Name("settings.edit")
		route.Patch("/settings/profile", settings.UpdateProfile).Name("settings.profile.update")
		route.Put("/settings/password", settings.UpdatePassword).Name("settings.password.update")
		route.Post("/settings/tokens", apitokens.Store).Name("settings.tokens.store").
			Middleware(auth.RequireVerifiedEmail{})
		route.Delete("/settings/tokens/{token}", apitokens.Destroy).Name("settings.tokens.destroy")
		route.Patch("/settings/features/{feature}", featureflags.Update).Name("settings.features.update")
		route.Delete("/settings/social", sociallogin.Unlink).Name("settings.social.unlink")
		route.Delete("/settings/sessions/{session}", activesessions.Destroy).Name("settings.sessions.destroy")
		route.Post("/settings/sessions/logout-others", activesessions.DestroyOthers).Name("settings.sessions.logout_others")

		route.Patch("/notifications/{notification}", notifications.Update).Name("notifications.update")
		route.Delete("/notifications/{notification}", notifications.Destroy).Name("notifications.destroy")
		route.Post("/notifications/read-all", notificationreads.Store).Name("notifications.read_all")
		route.Post("/reminders/check", reminderchecks.Store).Name("reminders.check")
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
