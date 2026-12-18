package workflows

import (
	"context"
	"fmt"

	"go.laravel.com/broadcast"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"
	"go.laravel.com/workflow"

	"app/actions"
	"app/events"
	"app/models"
)

type RolloverResult struct {
	ProjectName  string `json:"project_name"`
	UpdatedCount int    `json:"updated_count"`
	NewDueDate   string `json:"new_due_date"`
}

type SprintRollover struct {
	ProjectID int64 `json:"project_id"`
	UserID    int64 `json:"user_id"`
	ShiftDays int   `json:"shift_days"`
}

func (SprintRollover) WorkflowName() string {
	return "project.sprint_rollover"
}

func (w SprintRollover) Handle(run *workflow.Run) (RolloverResult, error) {
	run.SetAttribute("stage", "scanning")
	taskIDs, err := run.Step("find overdue tasks", w.findOverdueTaskIDs)
	if err != nil {
		return RolloverResult{}, err
	}

	run.SetAttribute("stage", "rescheduling")
	result, err := run.Step("reschedule overdue tasks", w.rescheduleTasks(taskIDs))
	if err != nil {
		return RolloverResult{}, err
	}

	run.SetAttribute("stage", "notifying")
	if err := run.Do("record audit and notify", w.notifyAndAudit(result)); err != nil {
		return RolloverResult{}, err
	}

	run.SetAttribute("stage", "completed")
	return result, nil
}

func (w SprintRollover) findOverdueTaskIDs(ctx context.Context) ([]int64, error) {
	todayStr := date.Now(ctx).Format("2006-01-02")
	tasks, err := model.Query[models.Task]().
		WhereEq("project_id", w.ProjectID).
		WhereNe("status", models.TaskStatusDone).
		WhereNotNull("due_date").
		WhereLt("due_date", todayStr).
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	ids := make([]int64, 0, len(tasks))
	for _, tk := range tasks {
		ids = append(ids, tk.ID)
	}
	return ids, nil
}

func (w SprintRollover) rescheduleTasks(taskIDs []int64) func(context.Context) (RolloverResult, error) {
	return func(ctx context.Context) (RolloverResult, error) {
		project, err := model.Find[models.Project](ctx, w.ProjectID)
		if err != nil {
			return RolloverResult{}, err
		}

		days := w.ShiftDays
		if days < 1 {
			days = 7
		}
		newDue := date.Now(ctx).AddDate(0, 0, days).Format("2006-01-02")

		if len(taskIDs) > 0 {
			if err := db.Transaction(ctx, func(tx context.Context) error {
				_, err := model.Query[models.Task]().
					WhereIn("id", taskIDs).
					Update(tx, db.Values{"due_date": newDue})
				return err
			}); err != nil {
				return RolloverResult{}, err
			}
		}

		return RolloverResult{
			ProjectName:  project.Name,
			UpdatedCount: len(taskIDs),
			NewDueDate:   newDue,
		}, nil
	}
}

func (w SprintRollover) notifyAndAudit(result RolloverResult) func(context.Context) error {
	return func(ctx context.Context) error {
		projectID := w.ProjectID
		details := fmt.Sprintf("Rolled over %d overdue tasks to %s", result.UpdatedCount, result.NewDueDate)
		if err := event.Dispatch(ctx, events.ActivityRecorded{
			UserID:       w.UserID,
			ProjectID:    &projectID,
			Action:       "workflow.sprint_rollover",
			SubjectType:  "project",
			SubjectTitle: result.ProjectName,
			Details:      details,
		}); err != nil {
			return err
		}

		participants, err := models.ProjectParticipantIDs(ctx, w.ProjectID)
		if err != nil {
			participants = []int64{w.UserID}
		}

		actionURL := fmt.Sprintf("/dashboard?project_id=%d", w.ProjectID)
		for _, uid := range participants {
			notif := models.Notification{
				UserID:    uid,
				Kind:      models.NotificationKindSprintRollover,
				Title:     fmt.Sprintf("Sprint rollover complete: %s", result.ProjectName),
				Body:      details,
				ActionURL: &actionURL,
			}
			if err := model.Create(ctx, &notif); err != nil {
				return err
			}
		}

		return actions.BroadcastWorkspaceSync(broadcast.ToOthers(ctx), participants, "task", "sprint_rollover")
	}
}
