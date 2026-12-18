package tasks

import (
	"context"
	"fmt"
	"slices"

	"go.laravel.com/auth"
	"go.laravel.com/broadcast"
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
)

type StoreTask struct {
	ProjectID   *int64  `json:"project_id"`
	AssigneeID  *int64  `json:"assignee_id"`
	Title       string  `json:"title"`
	Description *string `json:"description"`
	Status      string  `json:"status"`
	Priority    string  `json:"priority"`
	DueDate     *string `json:"due_date"`

	userID int64
}

func (f *StoreTask) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ProjectID, validateAccessibleProject(f.userID, &f.ProjectID)),
		rule.Field(&f.AssigneeID, validateProjectAssignee(f.userID, func() *int64 { return f.ProjectID }, &f.AssigneeID)),
		rule.Field(&f.Title, rule.Required, rule.Max(200)),
		rule.Field(&f.Description, rule.Max(2000)),
		rule.Field(&f.Status, rule.In(models.TaskStatusTodo, models.TaskStatusInProgress, models.TaskStatusDone)),
		rule.Field(&f.Priority, rule.In(models.TaskPriorityLow, models.TaskPriorityMedium, models.TaskPriorityHigh)),
		rule.Field(&f.DueDate, rule.DateFormat("2006-01-02")),
	)
}

type UpdateTask struct {
	ProjectID   validation.Sometimes[*int64]  `json:"project_id"`
	AssigneeID  validation.Sometimes[*int64]  `json:"assignee_id"`
	Title       validation.Sometimes[string]  `json:"title"`
	Description validation.Sometimes[*string] `json:"description"`
	Status      validation.Sometimes[string]  `json:"status"`
	Priority    validation.Sometimes[string]  `json:"priority"`
	DueDate     validation.Sometimes[*string] `json:"due_date"`

	userID           int64
	taskOwnerID      int64
	currentProjectID *int64
}

func (f *UpdateTask) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ProjectID, validateAccessibleProject(f.userID, &f.ProjectID.Value)),
		rule.Field(&f.AssigneeID, validateProjectAssignee(
			f.taskOwnerID,
			func() *int64 {
				if f.ProjectID.Present {
					return f.ProjectID.Value
				}
				return f.currentProjectID
			},
			&f.AssigneeID.Value,
		)),
		rule.Field(&f.Title, rule.Required, rule.Max(200)),
		rule.Field(&f.Description, rule.Max(2000)),
		rule.Field(&f.Status, rule.Required, rule.In(models.TaskStatusTodo, models.TaskStatusInProgress, models.TaskStatusDone)),
		rule.Field(&f.Priority, rule.Required, rule.In(models.TaskPriorityLow, models.TaskPriorityMedium, models.TaskPriorityHigh)),
		rule.Field(&f.DueDate, rule.DateFormat("2006-01-02")),
	)
}

func validateAccessibleProject(userID int64, projectIDPtr **int64) rule.Func {
	return func(ctx context.Context, field validation.Field) error {
		pid := *projectIDPtr
		if pid == nil {
			return nil
		}
		allowed, err := models.CanAccessProjectID(ctx, *pid, userID)
		if err != nil {
			return err
		}
		if !allowed {
			return field.Fail("The selected project is invalid.")
		}
		return nil
	}
}

func validateProjectAssignee(fallbackOwnerID int64, getProjectID func() *int64, assigneeIDPtr **int64) rule.Func {
	return func(ctx context.Context, field validation.Field) error {
		aid := *assigneeIDPtr
		if aid == nil {
			return nil
		}

		pid := getProjectID()
		if pid == nil {
			if *aid != fallbackOwnerID {
				return field.Fail("Uncategorized tasks can only be assigned to their owner.")
			}
			return nil
		}

		participants, err := models.ProjectParticipantIDs(ctx, *pid)
		if err != nil {
			return err
		}
		if !slices.Contains(participants, *aid) {
			return field.Fail("The selected assignee is not a member of this project.")
		}
		return nil
	}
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

	task := models.Task{
		UserID:      user.ID,
		ProjectID:   form.ProjectID,
		AssigneeID:  form.AssigneeID,
		Title:       form.Title,
		Description: form.Description,
		Status:      status,
		Priority:    priority,
		DueDate:     form.DueDate,
	}
	if err := model.Create(r, &task); err != nil {
		return web.Fail(err)
	}

	if form.AssigneeID != nil && *form.AssigneeID != user.ID {
		if err := notifyAssignee(r, *form.AssigneeID, user.Name, &task); err != nil {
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

	if err := model.Update(r, &task, db.Values{
		"project_id":  form.ProjectID,
		"assignee_id": form.AssigneeID,
		"title":       form.Title,
		"description": form.Description,
		"status":      form.Status,
		"priority":    form.Priority,
		"due_date":    form.DueDate,
	}); err != nil {
		return web.Fail(err)
	}

	if form.AssigneeID.Present && form.AssigneeID.Value != nil {
		newAssigneeID := *form.AssigneeID.Value
		changed := oldAssigneeID == nil || *oldAssigneeID != newAssigneeID
		if changed && newAssigneeID != currentUser.ID {
			if err := notifyAssignee(r, newAssigneeID, currentUser.Name, &task); err != nil {
				return web.Fail(err)
			}
		}
	}

	activityAction := "task.updated"
	activityDetails := ""
	if oldStatus != models.TaskStatusDone && task.Status == models.TaskStatusDone {
		activityAction = "task.completed"
		activityDetails = "Marked as done"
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

func notifyAssignee(r *web.Request, assigneeID int64, actorName string, task *models.Task) error {
	actionURL := fmt.Sprintf("/dashboard?task=%d", task.ID)
	taskID := task.ID
	notif := models.Notification{
		UserID:    assigneeID,
		TaskID:    &taskID,
		Kind:      models.NotificationKindTaskAssigned,
		Title:     fmt.Sprintf("Assigned to task: %s", task.Title),
		Body:      fmt.Sprintf("%s assigned this task to you (%s priority).", actorName, task.Priority),
		ActionURL: &actionURL,
	}
	return model.Create(r, &notif)
}
