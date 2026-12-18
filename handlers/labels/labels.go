package labels

import (
	"fmt"

	"go.laravel.com/auth"
	"go.laravel.com/broadcast"
	"go.laravel.com/db"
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

type StoreLabel struct {
	Name  string `json:"name"`
	Color string `json:"color"`

	projectID int64
}

func (f *StoreLabel) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Bail, rule.Required, rule.Max(50), model.Unique[models.Label]().Where("project_id", f.projectID)),
		rule.Field(&f.Color, rule.In(models.ProjectColors...)),
	)
}

type UpdateLabel struct {
	Name  validation.Sometimes[string] `json:"name"`
	Color validation.Sometimes[string] `json:"color"`

	projectID int64
	label     *models.Label
}

func (f *UpdateLabel) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Bail, rule.Required, rule.Max(50), model.Unique[models.Label]().Where("project_id", f.projectID).Ignore(f.label)),
		rule.Field(&f.Color, rule.Required, rule.In(models.ProjectColors...)),
	)
}

func Store(r *web.Request) *web.Response {
	project, err := model.FromRoute[models.Project](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageLabels(&project)); err != nil {
		return web.Fail(err)
	}

	form := StoreLabel{projectID: project.ID}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	color := form.Color
	if color == "" {
		color = "indigo"
	}

	label := models.Label{
		ProjectID: project.ID,
		Name:      form.Name,
		Color:     color,
	}
	if err := model.Create(r, &label); err != nil {
		return web.Fail(err)
	}

	projectID := project.ID
	if err := event.Dispatch(r, events.ActivityRecorded{
		UserID:       models.CurrentUser(r).ID,
		ProjectID:    &projectID,
		Action:       "label.created",
		SubjectType:  "label",
		SubjectTitle: label.Name,
		Details:      fmt.Sprintf("Added %s label to %s", label.Color, project.Name),
	}); err != nil {
		return web.Fail(err)
	}

	participants, _ := models.ProjectParticipantIDs(r, project.ID)
	if len(participants) > 0 {
		if err := actions.BroadcastWorkspaceSync(broadcast.ToOthers(r), participants, "label", "created"); err != nil {
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Label %q added.", label.Name))

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	project, err := model.FromRoute[models.Project](r)
	if err != nil {
		return web.Fail(err)
	}

	label, err := model.Related[models.Label](&project).FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageLabel(&project, &label)); err != nil {
		return web.Fail(err)
	}

	form := UpdateLabel{
		projectID: project.ID,
		label:     &label,
	}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &label, db.Values{
		"name":  form.Name,
		"color": form.Color,
	}); err != nil {
		return web.Fail(err)
	}

	participants, _ := models.ProjectParticipantIDs(r, project.ID)
	if len(participants) > 0 {
		if err := actions.BroadcastWorkspaceSync(broadcast.ToOthers(r), participants, "label", "updated"); err != nil {
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "toast", "Label updated.")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	project, err := model.FromRoute[models.Project](r)
	if err != nil {
		return web.Fail(err)
	}

	label, err := model.Related[models.Label](&project).FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageLabel(&project, &label)); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &label); err != nil {
		return web.Fail(err)
	}

	participants, _ := models.ProjectParticipantIDs(r, project.ID)
	if len(participants) > 0 {
		if err := actions.BroadcastWorkspaceSync(broadcast.ToOthers(r), participants, "label", "deleted"); err != nil {
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "toast", "Label removed.")

	return web.Back()
}
