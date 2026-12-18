package attachments

import (
	"errors"
	"io/fs"

	"go.laravel.com/auth"
	"go.laravel.com/broadcast"
	"go.laravel.com/event"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/events"
	"app/models"
)

type StoreAttachment struct {
	File *web.Upload `json:"file"`
}

func (f *StoreAttachment) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.File, rule.Required, rule.File, rule.Max(10240)),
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

	form, err := r.Validate[StoreAttachment]()
	if err != nil {
		return web.Fail(err)
	}

	path, err := form.File.Store(r, storage.From(r), "attachments")
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)

	attachment := models.Attachment{
		TaskID:   task.ID,
		UserID:   user.ID,
		Name:     form.File.Name,
		Path:     path,
		MimeType: form.File.ContentType(),
		Size:     form.File.Size,
	}
	if err := model.Create(r, &attachment); err != nil {
		_ = storage.Delete(r, path)
		return web.Fail(err)
	}

	taskID := task.ID
	if err := event.Dispatch(r, events.ActivityRecorded{
		UserID:       user.ID,
		ProjectID:    task.ProjectID,
		TaskID:       &taskID,
		Action:       "attachment.uploaded",
		SubjectType:  "attachment",
		SubjectTitle: attachment.Name,
		Details:      "Uploaded to " + task.Title,
	}); err != nil {
		return web.Fail(err)
	}

	if err := actions.BroadcastTaskSync(broadcast.ToOthers(r), task.UserID, task.ProjectID, "attachment", "created"); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Attachment uploaded.")

	return web.Back()
}

func Show(r *web.Request) *web.Response {
	task, err := model.FromRoute[models.Task](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewTask(&task)); err != nil {
		return web.Fail(err)
	}

	attachment, err := model.Related[models.Attachment](&task).FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.DiskDownload(storage.From(r), attachment.Path, attachment.Name)
}

func Destroy(r *web.Request) *web.Response {
	task, err := model.FromRoute[models.Task](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.UpdateTask(&task)); err != nil {
		return web.Fail(err)
	}

	attachment, err := model.Related[models.Attachment](&task).FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &attachment); err != nil {
		return web.Fail(err)
	}

	if err := storage.Delete(r, attachment.Path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return web.Fail(err)
	}

	if err := actions.BroadcastTaskSync(broadcast.ToOthers(r), task.UserID, task.ProjectID, "attachment", "deleted"); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Attachment deleted.")

	return web.Back()
}
