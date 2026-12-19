package comments

import (
	"go.laravel.com/auth"
	"go.laravel.com/broadcast"
	"go.laravel.com/event"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/events"
	"app/models"
)

type StoreComment struct {
	Body string `json:"body"`
}

func (f *StoreComment) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Body, rule.Required, rule.Max(2000)),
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

	form, err := r.Validate[StoreComment]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)

	comment := models.Comment{
		TaskID: task.ID,
		UserID: user.ID,
		Body:   form.Body,
	}
	if err := model.Create(r, &comment); err != nil {
		return web.Fail(err)
	}

	taskID := task.ID
	if err := event.Dispatch(r, events.ActivityRecorded{
		UserID:       user.ID,
		ProjectID:    task.ProjectID,
		TaskID:       &taskID,
		Action:       "comment.created",
		SubjectType:  "comment",
		SubjectTitle: task.Title,
		Details:      form.Body,
	}); err != nil {
		return web.Fail(err)
	}

	if _, err := actions.ExtractAndNotifyMentions(r, user, &task, form.Body); err != nil {
		return web.Fail(err)
	}

	if err := actions.BroadcastTaskSync(broadcast.ToOthers(r), task.UserID, task.ProjectID, "comment", "created"); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Comment added.")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	task, err := model.FromRoute[models.Task](r)
	if err != nil {
		return web.Fail(err)
	}

	comment, err := model.Related[models.Comment](&task).FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.DeleteComment(&task, &comment)); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &comment); err != nil {
		return web.Fail(err)
	}

	if err := actions.BroadcastTaskSync(broadcast.ToOthers(r), task.UserID, task.ProjectID, "comment", "deleted"); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Comment deleted.")

	return web.Back()
}
