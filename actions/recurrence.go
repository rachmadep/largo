package actions

import (
	"context"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/events"
	"app/models"
)

func SpawnNextRecurrenceIfNeeded(ctx context.Context, task *models.Task) (*models.Task, error) {
	if task.RecurrenceRule == nil || *task.RecurrenceRule == "" {
		return nil, nil
	}

	interval := task.RecurrenceInterval
	if interval < 1 {
		interval = 1
	}

	baseDate := date.Now(ctx).Format("2006-01-02")
	if task.NextRecurrenceAt != nil && *task.NextRecurrenceAt != "" {
		baseDate = *task.NextRecurrenceAt
	} else if task.DueDate != nil && *task.DueDate != "" {
		baseDate = *task.DueDate
	}

	nextDue := models.ComputeNextRecurrenceDate(baseDate, *task.RecurrenceRule, interval)
	if nextDue == "" {
		return nil, nil
	}

	rootID := task.ID
	if task.RecurrenceParentID != nil && *task.RecurrenceParentID > 0 {
		rootID = *task.RecurrenceParentID
	}

	// Idempotency guard: do not spawn duplicate occurrence for the same series and due date.
	exists, err := model.Query[models.Task]().
		WhereEq("recurrence_parent_id", rootID).
		WhereEq("due_date", nextDue).
		Exists(ctx)
	if err != nil {
		return nil, err
	}
	if exists {
		if task.NextRecurrenceAt != nil {
			_ = model.Update(ctx, task, db.Values{"next_recurrence_at": nil})
		}
		return nil, nil
	}

	rule := *task.RecurrenceRule
	nextNext := models.ComputeNextRecurrenceDate(nextDue, rule, interval)
	child := models.Task{
		UserID:             task.UserID,
		ProjectID:          task.ProjectID,
		AssigneeID:         task.AssigneeID,
		Title:              task.Title,
		Description:        task.Description,
		Status:             models.TaskStatusTodo,
		Priority:           task.Priority,
		DueDate:            &nextDue,
		RecurrenceRule:     &rule,
		RecurrenceInterval: interval,
		NextRecurrenceAt:   &nextNext,
		RecurrenceParentID: &rootID,
	}
	if err := model.Create(ctx, &child); err != nil {
		return nil, err
	}

	// Copy labels from parent task.
	labelIDs, err := db.Table("label_task").WhereEq("task_id", task.ID).Pluck[int64](ctx, "label_id")
	if err == nil && len(labelIDs) > 0 {
		_, _ = model.Sync(ctx, &child, "labels", labelIDs)
	}

	// Copy checklist subtasks reset to incomplete.
	subtasks, err := model.Query[models.Subtask]().WhereEq("task_id", task.ID).OrderBy("id").Get(ctx)
	if err == nil {
		for _, s := range subtasks {
			clone := models.Subtask{
				TaskID:    child.ID,
				Title:     s.Title,
				Completed: false,
			}
			_ = model.Create(ctx, &clone)
		}
	}

	// Clear next_recurrence_at on the completed/processed parent so it won't re-spawn.
	if err := model.Update(ctx, task, db.Values{"next_recurrence_at": nil}); err != nil {
		return &child, err
	}

	childID := child.ID
	_ = event.Dispatch(ctx, events.ActivityRecorded{
		UserID:       task.UserID,
		ProjectID:    task.ProjectID,
		TaskID:       &childID,
		Action:       "task.recurred",
		SubjectType:  "task",
		SubjectTitle: child.Title,
		Details:      fmt.Sprintf("Scheduled next %s occurrence for %s", rule, nextDue),
	})
	_ = BroadcastTaskSync(ctx, task.UserID, task.ProjectID, "task", "created")

	return &child, nil
}

func ProcessDueRecurringTasks(ctx context.Context) (int, error) {
	today := date.Now(ctx).Format("2006-01-02")

	dueTasks, err := model.Query[models.Task]().
		WhereNotNull("recurrence_rule").
		WhereNotNull("next_recurrence_at").
		Where("next_recurrence_at", "<=", today).
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return 0, err
	}

	spawned := 0
	for i := range dueTasks {
		child, err := SpawnNextRecurrenceIfNeeded(ctx, &dueTasks[i])
		if err != nil {
			return spawned, err
		}
		if child != nil {
			spawned++
		}
	}

	return spawned, nil
}
