package taskbatches

import (
	"context"
	"fmt"
	"net/http"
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
	"app/rules"
)

const (
	ActionStatus   = "status"
	ActionPriority = "priority"
	ActionAssignee = "assignee"
	ActionProject  = "project"
	ActionDelete   = "delete"
)

type BulkTaskAction struct {
	TaskIDs    []int64 `json:"task_ids"`
	Action     string  `json:"action"`
	Status     string  `json:"status"`
	Priority   string  `json:"priority"`
	AssigneeID *int64  `json:"assignee_id"`
	ProjectID  *int64  `json:"project_id"`

	userID int64
}

func (f *BulkTaskAction) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.TaskIDs, rule.Required, rule.Min(1), rule.Max(100)),
		rule.Field(&f.Action, rule.Required, rule.In(ActionStatus, ActionPriority, ActionAssignee, ActionProject, ActionDelete)),
		rule.Field(&f.Status, rule.When(f.Action == ActionStatus, rule.Required, rule.In(models.TaskStatusTodo, models.TaskStatusInProgress, models.TaskStatusDone))),
		rule.Field(&f.Priority, rule.When(f.Action == ActionPriority, rule.Required, rule.In(models.TaskPriorityLow, models.TaskPriorityMedium, models.TaskPriorityHigh))),
		rule.Field(&f.ProjectID, rule.When(f.Action == ActionProject, rules.AccessibleProject(f.userID, &f.ProjectID))),
	)
}

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	form := BulkTaskAction{userID: user.ID}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	uniqueIDs := make([]int64, 0, len(form.TaskIDs))
	for _, id := range form.TaskIDs {
		if id > 0 && !slices.Contains(uniqueIDs, id) {
			uniqueIDs = append(uniqueIDs, id)
		}
	}
	if len(uniqueIDs) == 0 {
		return web.Abort(http.StatusUnprocessableEntity)
	}

	tasks, err := model.Query[models.Task]().WhereIn("id", uniqueIDs).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if len(tasks) != len(uniqueIDs) {
		return web.Abort(http.StatusNotFound)
	}

	for i := range tasks {
		ability := models.UpdateTask(&tasks[i])
		if form.Action == ActionDelete {
			ability = models.DeleteTask(&tasks[i])
		}
		if err := auth.Authorize(r, ability); err != nil {
			return web.Fail(err)
		}
	}

	if form.Action == ActionAssignee && form.AssigneeID != nil {
		for i := range tasks {
			if err := validateAssigneeForTask(r, &tasks[i], *form.AssigneeID); err != nil {
				return web.Fail(err)
			}
		}
	}

	var attachmentPaths []string
	if form.Action == ActionDelete {
		attachments, err := model.Query[models.Attachment]().WhereIn("task_id", uniqueIDs).Get(r)
		if err != nil {
			return web.Fail(err)
		}
		for _, att := range attachments {
			attachmentPaths = append(attachmentPaths, att.Path)
		}
	}

	if err := db.Transaction(r, func(ctx context.Context) error {
		switch form.Action {
		case ActionStatus:
			for i := range tasks {
				if err := model.Update(ctx, &tasks[i], db.Values{"status": form.Status}); err != nil {
					return err
				}
			}
		case ActionPriority:
			for i := range tasks {
				if err := model.Update(ctx, &tasks[i], db.Values{"priority": form.Priority}); err != nil {
					return err
				}
			}
		case ActionAssignee:
			for i := range tasks {
				if err := model.Update(ctx, &tasks[i], db.Values{"assignee_id": form.AssigneeID}); err != nil {
					return err
				}
			}
		case ActionProject:
			for i := range tasks {
				values := db.Values{"project_id": form.ProjectID}
				changedProject := (tasks[i].ProjectID == nil && form.ProjectID != nil) ||
					(tasks[i].ProjectID != nil && form.ProjectID == nil) ||
					(tasks[i].ProjectID != nil && form.ProjectID != nil && *tasks[i].ProjectID != *form.ProjectID)
				if changedProject {
					if form.ProjectID == nil && tasks[i].AssigneeID != nil && *tasks[i].AssigneeID != tasks[i].UserID {
						values["assignee_id"] = nil
					}
					if _, err := model.Sync(ctx, &tasks[i], "labels", []int64{}); err != nil {
						return err
					}
				}
				if err := model.Update(ctx, &tasks[i], values); err != nil {
					return err
				}
			}
		case ActionDelete:
			for i := range tasks {
				if err := model.Delete(ctx, &tasks[i]); err != nil {
					return err
				}
			}
		}
		return nil
	}); err != nil {
		return web.Fail(err)
	}

	for _, path := range attachmentPaths {
		_ = storage.Delete(r, path)
	}

	if err := event.Dispatch(r, events.ActivityRecorded{
		UserID:       user.ID,
		Action:       "task.bulk_" + form.Action,
		SubjectType:  "task",
		SubjectTitle: fmt.Sprintf("%d tasks", len(tasks)),
		Details:      fmt.Sprintf("Bulk %s applied to %d tasks", form.Action, len(tasks)),
	}); err != nil {
		return web.Fail(err)
	}

	syncNotified := make(map[int64]bool)
	for i := range tasks {
		if tasks[i].ProjectID != nil {
			pid := *tasks[i].ProjectID
			if !syncNotified[pid] {
				syncNotified[pid] = true
				_ = actions.BroadcastTaskSync(broadcast.ToOthers(r), tasks[i].UserID, &pid, "task", "bulk_"+form.Action)
			}
		}
	}
	if form.Action == ActionProject && form.ProjectID != nil && !syncNotified[*form.ProjectID] {
		_ = actions.BroadcastTaskSync(broadcast.ToOthers(r), user.ID, form.ProjectID, "task", "bulk_project")
	}
	if len(syncNotified) == 0 {
		_ = actions.BroadcastTaskSync(broadcast.ToOthers(r), user.ID, nil, "task", "bulk_"+form.Action)
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Updated %d tasks.", len(tasks)))

	return web.Back()
}

func validateAssigneeForTask(ctx context.Context, task *models.Task, assigneeID int64) error {
	if task.ProjectID == nil {
		if assigneeID != task.UserID {
			return &web.InputError{
				Fields: validation.Errors{{Field: "assignee_id", Messages: []string{"Uncategorized tasks can only be assigned to their owner."}}},
			}
		}
		return nil
	}

	participants, err := models.ProjectParticipantIDs(ctx, *task.ProjectID)
	if err != nil {
		return err
	}
	if !slices.Contains(participants, assigneeID) {
		return &web.InputError{
			Fields: validation.Errors{{Field: "assignee_id", Messages: []string{"The selected assignee is not a member of one or more selected projects."}}},
		}
	}
	return nil
}
