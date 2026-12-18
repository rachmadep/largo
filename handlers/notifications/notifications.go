package notifications

import (
	"go.laravel.com/auth"
	"go.laravel.com/broadcast"
	"go.laravel.com/date"
	"go.laravel.com/event"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/events"
	"app/models"
)

func Update(r *web.Request) *web.Response {
	notification, err := model.FromRoute[models.Notification](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageNotification(&notification)); err != nil {
		return web.Fail(err)
	}

	if notification.ReadAt == nil {
		now := date.Now(r)
		notification.ReadAt = &now
		if err := model.Save(r, &notification); err != nil {
			return web.Fail(err)
		}

		if err := event.Dispatch(broadcast.ToOthers(r), events.WorkspaceUpdated{
			UserID: models.CurrentUser(r).ID,
			Entity: "notification",
			Action: "read",
		}); err != nil {
			return web.Fail(err)
		}
	}

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	notification, err := model.FromRoute[models.Notification](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageNotification(&notification)); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &notification); err != nil {
		return web.Fail(err)
	}

	if err := event.Dispatch(broadcast.ToOthers(r), events.WorkspaceUpdated{
		UserID: models.CurrentUser(r).ID,
		Entity: "notification",
		Action: "deleted",
	}); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
