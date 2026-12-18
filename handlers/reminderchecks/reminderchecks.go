package reminderchecks

import (
	"go.laravel.com/inertia"
	"go.laravel.com/queue"
	"go.laravel.com/web"

	"app/jobs"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if _, err := queue.Dispatch(r, jobs.SendTaskDueReminders{UserID: user.ID}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Checking due and overdue task reminders in the background.")

	return web.Back()
}
