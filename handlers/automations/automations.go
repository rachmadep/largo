package automations

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
	"go.laravel.com/workflow"

	"app/events"
	"app/models"
	"app/workflows"
)

type StartRolloverForm struct {
	ShiftDays int `json:"shift_days"`
}

func (f *StartRolloverForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ShiftDays, rule.Required, rule.Min(1), rule.Max(30)),
	)
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	exportsList, err := model.Query[models.WorkspaceExport]().
		WhereEq("user_id", user.ID).
		With("project").
		OrderByDesc("id").
		Limit(20).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	runs, err := workflow.Runs(r, workflow.Filter{
		Attributes: map[string]string{
			"user_id": strconv.FormatInt(user.ID, 10),
		},
		Limit: 25,
	})
	if err != nil {
		return web.Fail(err)
	}

	accessibleIDs, err := models.AccessibleProjectIDs(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	projects := []models.Project{}
	if len(accessibleIDs) > 0 {
		projects, err = model.Query[models.Project]().
			WhereIn("id", accessibleIDs).
			OrderBy("name").
			OrderBy("id").
			Get(r)
		if err != nil {
			return web.Fail(err)
		}
	}

	liveEvent := events.WorkspaceUpdated{UserID: user.ID}

	return inertia.Render("Automations/Index", inertia.Props{
		"exports":  inertia.Live(exportsList, liveEvent).Throttle(300 * time.Millisecond),
		"runs":     inertia.Live(runs, liveEvent).Throttle(300 * time.Millisecond),
		"projects": projects,
	})
}

func StartRollover(r *web.Request) *web.Response {
	project, err := model.FromRoute[models.Project](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.UpdateProject(&project)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StartRolloverForm]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	key := fmt.Sprintf("rollover.project.%d", project.ID)
	started, err := workflow.Attribute("user_id", strconv.FormatInt(user.ID, 10)).
		Attribute("kind", "rollover").
		Attribute("project", project.Name).
		StartOnce(r, key, workflows.SprintRollover{
			ProjectID: project.ID,
			UserID:    user.ID,
			ShiftDays: form.ShiftDays,
		})
	if err != nil {
		return web.Fail(err)
	}

	if started.Outcome == workflow.StartedExisting {
		inertia.Flash(r, "toast", fmt.Sprintf("Sprint rollover already queued for %s.", project.Name))
	} else {
		inertia.Flash(r, "toast", fmt.Sprintf("Sprint rollover workflow started for %s (+%d days).", project.Name, form.ShiftDays))
	}

	return web.Back()
}

func RetryRun(r *web.Request) *web.Response {
	runID := workflow.RunID(r.PathValue("run"))
	run, found, err := workflow.Find(r, runID)
	if err != nil {
		return web.Fail(err)
	}
	if !found || run.Attributes["user_id"] != strconv.FormatInt(models.CurrentUser(r).ID, 10) {
		return web.Abort(http.StatusNotFound)
	}

	retried, err := workflow.Retry(r, runID)
	if err != nil {
		return web.Fail(err)
	}
	if !retried {
		inertia.Flash(r, "toast", "Run cannot be retried in its current state.")
		return web.Back()
	}

	inertia.Flash(r, "toast", "Workflow run queued for retry.")
	return web.Back()
}

func CancelRun(r *web.Request) *web.Response {
	runID := workflow.RunID(r.PathValue("run"))
	run, found, err := workflow.Find(r, runID)
	if err != nil {
		return web.Fail(err)
	}
	if !found || run.Attributes["user_id"] != strconv.FormatInt(models.CurrentUser(r).ID, 10) {
		return web.Abort(http.StatusNotFound)
	}

	cancelled, err := workflow.Cancel(r, runID, "Cancelled by user")
	if err != nil {
		return web.Fail(err)
	}
	if !cancelled {
		inertia.Flash(r, "toast", "Workflow run already finished.")
		return web.Back()
	}

	inertia.Flash(r, "toast", "Workflow run cancelled.")
	return web.Back()
}
