package notificationreads

import (
	"go.laravel.com/broadcast"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/events"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	_, err := model.Query[models.Notification]().
		WhereEq("user_id", user.ID).
		WhereNull("read_at").
		Update(r, db.Values{"read_at": date.Now(r)})
	if err != nil {
		return web.Fail(err)
	}

	if err := event.Dispatch(broadcast.ToOthers(r), events.WorkspaceUpdated{
		UserID: user.ID,
		Entity: "notification",
		Action: "read_all",
	}); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
