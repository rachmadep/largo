package tasks

import (
	"fmt"

	"go.laravel.com/auth"
	"go.laravel.com/broadcast"
	"go.laravel.com/date"
	"go.laravel.com/db"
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
	"app/rules"
)

type StoreTask struct {
	ProjectID          *int64  `json:"project_id"`
	AssigneeID         *int64  `json:"assignee_id"`
	Title              string  `json:"title"`
	Description        *string `json:"description"`
	Status             string  `json:"status"`
	Priority           string  `json:"priority"`
	DueDate            *string `json:"due_date"`
	RecurrenceRule     *string `json:"recurrence_rule"`
	RecurrenceInterval int     `json:"recurrence_interval"`
	LabelIDs           []int64 `json:"label_ids"`

	userID int64
}

func (f *StoreTask) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ProjectID, rules.AccessibleProject(f.userID, &f.ProjectID)),
		rule.Field(&f.AssigneeID, rules.ProjectAssignee(f.userID, func() *int64 { return f.ProjectID }, &f.AssigneeID)),
		rule.Field(&f.Title, rule.Required, rule.Max(200)),
		rule.Field(&f.Description, rule.Max(2000)),
		rule.Field(&f.Status, rule.In(models.TaskStatusTodo, models.TaskStatusInProgress, models.TaskStatusDone)),
		rule.Field(&f.Priority, rule.In(models.TaskPriorityLow, models.TaskPriorityMedium, models.TaskPriorityHigh)),
		rule.Field(&f.DueDate, rule.DateFormat("2006-01-02")),
		rule.Field(&f.RecurrenceRule, rule.In(models.RecurrenceDaily, models.RecurrenceWeekly, models.RecurrenceMonthly)),
		rule.Field(&f.RecurrenceInterval, rule.Min(0), rule.Max(30)),
		rule.Field(&f.LabelIDs, rule.Max(15), rules.ProjectLabels(func() *int64 { return f.ProjectID }, &f.LabelIDs)),
	)
}

type UpdateTask struct {
	ProjectID          validation.Sometimes[*int64]  `json:"project_id"`
	AssigneeID         validation.Sometimes[*int64]  `json:"assignee_id"`
	Title              validation.Sometimes[string]  `json:"title"`
	Description        validation.Sometimes[*string] `json:"description"`
	Status             validation.Sometimes[string]  `json:"status"`
	Priority           validation.Sometimes[string]  `json:"priority"`
	DueDate            validation.Sometimes[*string] `json:"due_date"`
	RecurrenceRule     validation.Sometimes[*string] `json:"recurrence_rule"`
	RecurrenceInterval validation.Sometimes[int]     `json:"recurrence_interval"`
	LabelIDs           validation.Sometimes[[]int64] `json:"label_ids"`

	userID           int64
	taskOwnerID      int64
	currentProjectID *int64
}

func (f *UpdateTask) Rules() validation.Rules {
	targetProject := func() *int64 {
		if f.ProjectID.Present {
			return f.ProjectID.Value
		}
		return f.currentProjectID
	}

	return validation.For(f,
		rule.Field(&f.ProjectID, rules.AccessibleProject(f.userID, &f.ProjectID.Value)),
		rule.Field(&f.AssigneeID, rules.ProjectAssignee(
			f.taskOwnerID,
			targetProject,
			&f.AssigneeID.Value,
		)),
		rule.Field(&f.Title, rule.Required, rule.Max(200)),
		rule.Field(&f.Description, rule.Max(2000)),
		rule.Field(&f.Status, rule.Required, rule.In(models.TaskStatusTodo, models.TaskStatusInProgress, models.TaskStatusDone)),
		rule.Field(&f.Priority, rule.Required, rule.In(models.TaskPriorityLow, models.TaskPriorityMedium, models.TaskPriorityHigh)),
		rule.Field(&f.DueDate, rule.DateFormat("2006-01-02")),
		rule.Field(&f.RecurrenceRule, rule.In(models.RecurrenceDaily, models.RecurrenceWeekly, models.RecurrenceMonthly)),
		rule.Field(&f.RecurrenceInterval, rule.Min(1), rule.Max(30)),
		rule.Field(&f.LabelIDs, rule.Max(15), rules.ProjectLabels(targetProject, &f.LabelIDs.Value)),
	)
}

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	form := StoreTask{userID: user.ID}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	status := form.Status
	if status == "" {
		status = models.TaskStatusTodo
	}

	priority := form.Priority
	if priority == "" {
		priority = models.TaskPriorityMedium
	}

	interval := form.RecurrenceInterval
	if interval < 1 {
		interval = 1
	}

	var recurrenceRule *string
	var nextRecurrence *string
	if form.RecurrenceRule != nil && *form.RecurrenceRule != "" {
		rCopy := *form.RecurrenceRule
		recurrenceRule = &rCopy
		base := date.Now(r).Format("2006-01-02")
		if form.DueDate != nil && *form.DueDate != "" {
			base = *form.DueDate
		}
		next := models.ComputeNextRecurrenceDate(base, rCopy, interval)
		if next != "" {
			nextRecurrence = &next
		}
	}

	task := models.Task{
		UserID:             user.ID,
		ProjectID:          form.ProjectID,
		AssigneeID:         form.AssigneeID,
		Title:              form.Title,
		Description:        form.Description,
		Status:             status,
		Priority:           priority,
		DueDate:            form.DueDate,
		RecurrenceRule:     recurrenceRule,
		RecurrenceInterval: interval,
		NextRecurrenceAt:   nextRecurrence,
	}
	if err := model.Create(r, &task); err != nil {
		return web.Fail(err)
	}

	if len(form.LabelIDs) > 0 {
		if _, err := model.Sync(r, &task, "labels", form.LabelIDs); err != nil {
			return web.Fail(err)
		}
	}

	if form.AssigneeID != nil && *form.AssigneeID != user.ID {
		if err := actions.NotifyTaskAssignee(r, *form.AssigneeID, user.Name, &task); err != nil {
			return web.Fail(err)
		}
	}

	taskID := task.ID
	if err := event.Dispatch(r, events.ActivityRecorded{
		UserID:       user.ID,
		ProjectID:    task.ProjectID,
		TaskID:       &taskID,
		Action:       "task.created",
		SubjectType:  "task",
		SubjectTitle: task.Title,
		Details:      fmt.Sprintf("Created in %s (%s priority)", task.Status, task.Priority),
	}); err != nil {
		return web.Fail(err)
	}

	if err := actions.BroadcastTaskSync(broadcast.ToOthers(r), user.ID, task.ProjectID, "task", "created"); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Task created.")

	return web.RedirectRoute("dashboard")
}

func Update(r *web.Request) *web.Response {
	task, err := model.FromRoute[models.Task](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.UpdateTask(&task)); err != nil {
		return web.Fail(err)
	}

	currentUser := models.CurrentUser(r)
	oldStatus := task.Status
	oldProjectID := task.ProjectID
	oldAssigneeID := task.AssigneeID

	form := UpdateTask{
		userID:           currentUser.ID,
		taskOwnerID:      task.UserID,
		currentProjectID: task.ProjectID,
	}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	updates := db.Values{
		"project_id":          form.ProjectID,
		"assignee_id":         form.AssigneeID,
		"title":               form.Title,
		"description":         form.Description,
		"status":              form.Status,
		"priority":            form.Priority,
		"due_date":            form.DueDate,
		"recurrence_rule":     form.RecurrenceRule,
		"recurrence_interval": form.RecurrenceInterval,
	}
	if form.RecurrenceRule.Present {
		if form.RecurrenceRule.Value == nil || *form.RecurrenceRule.Value == "" {
			updates["next_recurrence_at"] = nil
		} else {
			interval := task.RecurrenceInterval
			if form.RecurrenceInterval.Present && form.RecurrenceInterval.Value >= 1 {
				interval = form.RecurrenceInterval.Value
			}
			if interval < 1 {
				interval = 1
			}
			base := date.Now(r).Format("2006-01-02")
			if form.DueDate.Present && form.DueDate.Value != nil && *form.DueDate.Value != "" {
				base = *form.DueDate.Value
			} else if task.DueDate != nil && *task.DueDate != "" {
				base = *task.DueDate
			}
			next := models.ComputeNextRecurrenceDate(base, *form.RecurrenceRule.Value, interval)
			if next != "" {
				updates["next_recurrence_at"] = next
			}
		}
	}

	if err := model.Update(r, &task, updates); err != nil {
		return web.Fail(err)
	}

	projectChanged := (oldProjectID == nil && task.ProjectID != nil) ||
		(oldProjectID != nil && task.ProjectID == nil) ||
		(oldProjectID != nil && task.ProjectID != nil && *oldProjectID != *task.ProjectID)
	if form.LabelIDs.Present {
		if _, err := model.Sync(r, &task, "labels", form.LabelIDs.Value); err != nil {
			return web.Fail(err)
		}
	} else if projectChanged {
		if _, err := model.Sync(r, &task, "labels", []int64{}); err != nil {
			return web.Fail(err)
		}
	}

	if form.AssigneeID.Present && form.AssigneeID.Value != nil {
		newAssigneeID := *form.AssigneeID.Value
		changed := oldAssigneeID == nil || *oldAssigneeID != newAssigneeID
		if changed && newAssigneeID != currentUser.ID {
			if err := actions.NotifyTaskAssignee(r, newAssigneeID, currentUser.Name, &task); err != nil {
				return web.Fail(err)
			}
		}
	}

	activityAction := "task.updated"
	activityDetails := ""
	if oldStatus != models.TaskStatusDone && task.Status == models.TaskStatusDone {
		activityAction = "task.completed"
		activityDetails = "Marked as done"
		if _, err := actions.SpawnNextRecurrenceIfNeeded(r, &task); err != nil {
			return web.Fail(err)
		}
	} else if oldStatus != task.Status {
		activityDetails = fmt.Sprintf("Moved from %s to %s", oldStatus, task.Status)
	}
	taskID := task.ID
	if err := event.Dispatch(r, events.ActivityRecorded{
		UserID:       currentUser.ID,
		ProjectID:    task.ProjectID,
		TaskID:       &taskID,
		Action:       activityAction,
		SubjectType:  "task",
		SubjectTitle: task.Title,
		Details:      activityDetails,
	}); err != nil {
		return web.Fail(err)
	}

	if err := actions.BroadcastTaskSync(broadcast.ToOthers(r), task.UserID, task.ProjectID, "task", "updated"); err != nil {
		return web.Fail(err)
	}
	if oldProjectID != nil && (task.ProjectID == nil || *oldProjectID != *task.ProjectID) {
		if err := actions.BroadcastTaskSync(broadcast.ToOthers(r), task.UserID, oldProjectID, "task", "updated"); err != nil {
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "toast", "Task updated.")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	task, err := model.FromRoute[models.Task](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.DeleteTask(&task)); err != nil {
		return web.Fail(err)
	}

	taskAttachments, err := model.Query[models.Attachment]().WhereEq("task_id", task.ID).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	projectID := task.ProjectID
	ownerID := task.UserID
	taskTitle := task.Title

	if err := model.Delete(r, &task); err != nil {
		return web.Fail(err)
	}

	for _, att := range taskAttachments {
		_ = storage.Delete(r, att.Path)
	}

	if err := event.Dispatch(r, events.ActivityRecorded{
		UserID:       models.CurrentUser(r).ID,
		ProjectID:    projectID,
		Action:       "task.deleted",
		SubjectType:  "task",
		SubjectTitle: taskTitle,
	}); err != nil {
		return web.Fail(err)
	}

	if err := actions.BroadcastTaskSync(broadcast.ToOthers(r), ownerID, projectID, "task", "deleted"); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Task deleted.")

	return web.Back()
}
