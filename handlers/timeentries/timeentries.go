package timeentries

import (
	"fmt"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/broadcast"
	"go.laravel.com/date"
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

type ManualTimeForm struct {
	DurationMinutes int     `json:"duration_minutes"`
	Note            *string `json:"note"`
}

func (f *ManualTimeForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.DurationMinutes, rule.Required, rule.Min(1), rule.Max(1440)),
		rule.Field(&f.Note, rule.Max(255)),
	)
}

func Start(r *web.Request) *web.Response {
	task, err := model.FromRoute[models.Task](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.UpdateTask(&task)); err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	now := date.Now(r)

	// Auto-stop any currently running timer for this user before starting a new one.
	running, err := model.Query[models.TimeEntry]().
		WhereEq("user_id", user.ID).
		WhereNull("ended_at").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	for i := range running {
		secs := int(now.Sub(running[i].StartedAt).Seconds())
		if secs < 1 {
			secs = 1
		}
		if err := model.Update(r, &running[i], db.Values{
			"ended_at":         now,
			"duration_seconds": secs,
		}); err != nil {
			return web.Fail(err)
		}
	}

	entry := models.TimeEntry{
		TaskID:    task.ID,
		UserID:    user.ID,
		StartedAt: now,
	}
	if err := model.Create(r, &entry); err != nil {
		return web.Fail(err)
	}

	actions.InvalidateWorkspaceCache(r, user.ID, task.UserID)
	if err := actions.BroadcastTaskSync(broadcast.ToOthers(r), task.UserID, task.ProjectID, "time_entry", "started"); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Timer started.")
	return web.Back()
}

func Stop(r *web.Request) *web.Response {
	task, err := model.FromRoute[models.Task](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.UpdateTask(&task)); err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	now := date.Now(r)

	running, err := model.Query[models.TimeEntry]().
		WhereEq("task_id", task.ID).
		WhereEq("user_id", user.ID).
		WhereNull("ended_at").
		OrderByDesc("id").
		First(r)
	if err != nil {
		if db.IsNotFound(err) {
			inertia.Flash(r, "toast", "No active timer for this task.")
			return web.Back()
		}
		return web.Fail(err)
	}

	secs := int(now.Sub(running.StartedAt).Seconds())
	if secs < 1 {
		secs = 1
	}

	if err := model.Update(r, &running, db.Values{
		"ended_at":         now,
		"duration_seconds": secs,
	}); err != nil {
		return web.Fail(err)
	}

	tid := task.ID
	_ = event.Dispatch(r, events.ActivityRecorded{
		UserID:       user.ID,
		ProjectID:    task.ProjectID,
		TaskID:       &tid,
		Action:       "time.logged",
		SubjectType:  "task",
		SubjectTitle: task.Title,
		Details:      fmt.Sprintf("Logged %s via timer", formatDurationCompact(secs)),
	})
	actions.InvalidateWorkspaceCache(r, user.ID, task.UserID)
	if err := actions.BroadcastTaskSync(broadcast.ToOthers(r), task.UserID, task.ProjectID, "time_entry", "stopped"); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Timer stopped (%s logged).", formatDurationCompact(secs)))
	return web.Back()
}

func Store(r *web.Request) *web.Response {
	task, err := model.FromRoute[models.Task](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.UpdateTask(&task)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[ManualTimeForm]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	now := date.Now(r)
	secs := form.DurationMinutes * 60
	var note *string
	if form.Note != nil && strings.TrimSpace(*form.Note) != "" {
		n := strings.TrimSpace(*form.Note)
		note = &n
	}

	entry := models.TimeEntry{
		TaskID:          task.ID,
		UserID:          user.ID,
		StartedAt:       now.Add(-time.Duration(secs) * time.Second),
		EndedAt:         &now,
		DurationSeconds: secs,
		Note:            note,
	}
	if err := model.Create(r, &entry); err != nil {
		return web.Fail(err)
	}

	tid := task.ID
	_ = event.Dispatch(r, events.ActivityRecorded{
		UserID:       user.ID,
		ProjectID:    task.ProjectID,
		TaskID:       &tid,
		Action:       "time.logged",
		SubjectType:  "task",
		SubjectTitle: task.Title,
		Details:      fmt.Sprintf("Logged %s manually", formatDurationCompact(secs)),
	})
	actions.InvalidateWorkspaceCache(r, user.ID, task.UserID)
	if err := actions.BroadcastTaskSync(broadcast.ToOthers(r), task.UserID, task.ProjectID, "time_entry", "created"); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Logged %s.", formatDurationCompact(secs)))
	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	task, err := model.FromRoute[models.Task](r)
	if err != nil {
		return web.Fail(err)
	}
	entry, err := model.Related[models.TimeEntry](&task).FromRoute(r, "entry")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ManageTimeEntry(&task, &entry)); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &entry); err != nil {
		return web.Fail(err)
	}

	actions.InvalidateWorkspaceCache(r, models.CurrentUser(r).ID, task.UserID)
	if err := actions.BroadcastTaskSync(broadcast.ToOthers(r), task.UserID, task.ProjectID, "time_entry", "deleted"); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Time entry deleted.")
	return web.Back()
}

func formatDurationCompact(secs int) string {
	h := secs / 3600
	m := (secs % 3600) / 60
	s := secs % 60
	if h > 0 {
		return fmt.Sprintf("%dh %dm", h, m)
	}
	if m > 0 {
		return fmt.Sprintf("%dm", m)
	}
	return fmt.Sprintf("%ds", s)
}
