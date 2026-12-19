package projects

import (
	"time"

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

type StoreProject struct {
	Name        string  `json:"name"`
	Description *string `json:"description"`
	Color       string  `json:"color"`

	userID int64
}

func (f *StoreProject) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Bail, rule.Required, rule.Max(100), model.Unique[models.Project]().Where("user_id", f.userID)),
		rule.Field(&f.Description, rule.Max(500)),
		rule.Field(&f.Color, rule.In(models.ProjectColors...)),
	)
}

type UpdateProject struct {
	Name        validation.Sometimes[string]  `json:"name"`
	Description validation.Sometimes[*string] `json:"description"`
	Color       validation.Sometimes[string]  `json:"color"`

	ownerID int64
	project *models.Project
}

func (f *UpdateProject) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Bail, rule.Required, rule.Max(100), model.Unique[models.Project]().Where("user_id", f.ownerID).Ignore(f.project)),
		rule.Field(&f.Description, rule.Max(500)),
		rule.Field(&f.Color, rule.Required, rule.In(models.ProjectColors...)),
	)
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	accessibleIDs, err := models.ScopedAccessibleProjectIDs(r, user)
	if err != nil {
		return web.Fail(err)
	}

	items := []models.Project{}
	if len(accessibleIDs) > 0 {
		items, err = model.Query[models.Project]().
			WhereIn("id", accessibleIDs).
			With("user").
			WithWhere("members", func(q *model.Builder[models.ProjectMember]) *model.Builder[models.ProjectMember] {
				return q.With("user").OrderBy("id")
			}).
			WithWhere("invitations", func(q *model.Builder[models.ProjectInvitation]) *model.Builder[models.ProjectInvitation] {
				return q.WhereNull("accepted_at").OrderByDesc("id")
			}).
			WithWhere("labels", func(q *model.Builder[models.Label]) *model.Builder[models.Label] {
				return q.OrderBy("name").OrderBy("id")
			}).
			WithCount("tasks").
			OrderBy("name").
			OrderBy("id").
			Get(r)
		if err != nil {
			return web.Fail(err)
		}
	}

	return inertia.Render("Projects/Index", inertia.Props{
		"projects": inertia.Live(items, events.WorkspaceUpdated{UserID: user.ID}).Throttle(300 * time.Millisecond),
		"colors":   models.ProjectColors,
	})
}

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	form := StoreProject{userID: user.ID}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	color := form.Color
	if color == "" {
		color = "indigo"
	}

	var workspaceID *int64
	if user.CurrentWorkspaceID != nil {
		if ok, _ := models.CanAccessWorkspaceID(r, *user.CurrentWorkspaceID, user.ID); ok {
			workspaceID = user.CurrentWorkspaceID
		}
	}

	project := models.Project{
		UserID:      user.ID,
		WorkspaceID: workspaceID,
		Name:        form.Name,
		Description: form.Description,
		Color:       color,
	}
	if err := model.Create(r, &project); err != nil {
		return web.Fail(err)
	}

	projectID := project.ID
	if err := event.Dispatch(r, events.ActivityRecorded{
		UserID:       user.ID,
		ProjectID:    &projectID,
		Action:       "project.created",
		SubjectType:  "project",
		SubjectTitle: project.Name,
	}); err != nil {
		return web.Fail(err)
	}

	if err := event.Dispatch(broadcast.ToOthers(r), events.WorkspaceUpdated{
		UserID: user.ID,
		Entity: "project",
		Action: "created",
	}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Project created.")

	return web.RedirectRoute("projects.index")
}

func Update(r *web.Request) *web.Response {
	project, err := model.FromRoute[models.Project](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.UpdateProject(&project)); err != nil {
		return web.Fail(err)
	}

	form := UpdateProject{
		ownerID: project.UserID,
		project: &project,
	}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &project, db.Values{
		"name":        form.Name,
		"description": form.Description,
		"color":       form.Color,
	}); err != nil {
		return web.Fail(err)
	}

	projectID := project.ID
	if err := event.Dispatch(r, events.ActivityRecorded{
		UserID:       models.CurrentUser(r).ID,
		ProjectID:    &projectID,
		Action:       "project.updated",
		SubjectType:  "project",
		SubjectTitle: project.Name,
	}); err != nil {
		return web.Fail(err)
	}

	participants, _ := models.ProjectParticipantIDs(r, project.ID)
	if len(participants) == 0 {
		participants = []int64{models.CurrentUser(r).ID}
	}
	if err := actions.BroadcastWorkspaceSync(broadcast.ToOthers(r), participants, "project", "updated"); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Project updated.")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	project, err := model.FromRoute[models.Project](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.DeleteProject(&project)); err != nil {
		return web.Fail(err)
	}

	projectTitle := project.Name
	participants, _ := models.ProjectParticipantIDs(r, project.ID)
	if len(participants) == 0 {
		participants = []int64{models.CurrentUser(r).ID}
	}

	if err := model.Delete(r, &project); err != nil {
		return web.Fail(err)
	}

	if err := event.Dispatch(r, events.ActivityRecorded{
		UserID:       models.CurrentUser(r).ID,
		Action:       "project.deleted",
		SubjectType:  "project",
		SubjectTitle: projectTitle,
	}); err != nil {
		return web.Fail(err)
	}

	if err := actions.BroadcastWorkspaceSync(broadcast.ToOthers(r), participants, "project", "deleted"); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Project deleted.")

	return web.Back()
}
