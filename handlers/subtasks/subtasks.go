package subtasks

import (
	"go.laravel.com/auth"
	"go.laravel.com/broadcast"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/events"
	"app/models"
)

type StoreSubtask struct {
	Title string `json:"title"`
}

func (f *StoreSubtask) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(200)),
	)
}

type UpdateSubtask struct {
	Title     validation.Sometimes[string] `json:"title"`
	Completed validation.Sometimes[bool]   `json:"completed"`
}

func (f *UpdateSubtask) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(200)),
	)
}

func Store(r *web.Request) *web.Response {
	task, err := model.FromRoute[models.Task](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.UpdateTask(&task)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StoreSubtask]()
	if err != nil {
		return web.Fail(err)
	}

	subtask := models.Subtask{
		TaskID: task.ID,
		Title:  form.Title,
	}
	if err := model.Create(r, &subtask); err != nil {
		return web.Fail(err)
	}

	if err := event.Dispatch(broadcast.ToOthers(r), events.WorkspaceUpdated{
		UserID: models.CurrentUser(r).ID,
		Entity: "subtask",
		Action: "created",
	}); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	task, err := model.FromRoute[models.Task](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.UpdateTask(&task)); err != nil {
		return web.Fail(err)
	}

	subtask, err := model.Related[models.Subtask](&task).FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateSubtask]()
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &subtask, db.Values{
		"title":     form.Title,
		"completed": form.Completed,
	}); err != nil {
		return web.Fail(err)
	}

	if err := event.Dispatch(broadcast.ToOthers(r), events.WorkspaceUpdated{
		UserID: models.CurrentUser(r).ID,
		Entity: "subtask",
		Action: "updated",
	}); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	task, err := model.FromRoute[models.Task](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.UpdateTask(&task)); err != nil {
		return web.Fail(err)
	}

	subtask, err := model.Related[models.Subtask](&task).FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &subtask); err != nil {
		return web.Fail(err)
	}

	if err := event.Dispatch(broadcast.ToOthers(r), events.WorkspaceUpdated{
		UserID: models.CurrentUser(r).ID,
		Entity: "subtask",
		Action: "deleted",
	}); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
