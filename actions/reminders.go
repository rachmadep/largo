package actions

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/event"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/urls"

	"app/events"
	"app/mails"
	"app/models"
)

type notificationKey struct {
	taskID int64
	kind   string
}

func SendDueTaskReminders(ctx context.Context, userID int64) (int, error) {
	now := date.Now(ctx)
	todayStr := now.Format("2006-01-02")
	tomorrowStr := now.AddDate(0, 0, 1).Format("2006-01-02")

	taskQuery := model.Query[models.Task]().
		WhereNe("status", models.TaskStatusDone).
		WhereNotNull("due_date").
		WhereLe("due_date", tomorrowStr).
		OrderBy("due_date").
		OrderBy("id")

	if userID > 0 {
		taskQuery = taskQuery.WhereEq("user_id", userID)
	}

	tasks, err := taskQuery.Get(ctx)
	if err != nil {
		return 0, fmt.Errorf("query due tasks: %w", err)
	}
	if len(tasks) == 0 {
		return 0, nil
	}

	tasksByUser := make(map[int64][]models.Task)
	userOrder := make([]int64, 0)
	for _, task := range tasks {
		if _, exists := tasksByUser[task.UserID]; !exists {
			userOrder = append(userOrder, task.UserID)
		}
		tasksByUser[task.UserID] = append(tasksByUser[task.UserID], task)
	}

	dashboardURL, routeErr := urls.Route(ctx, "dashboard")
	if routeErr != nil || dashboardURL == "" {
		dashboardURL = config.From(ctx).App.URL + "/dashboard"
	}

	cutoff := now.Add(-20 * time.Hour)
	totalCreated := 0

	for _, uid := range userOrder {
		user, err := model.Find[models.User](ctx, uid)
		if err != nil {
			continue
		}

		recent, err := model.Query[models.Notification]().
			WhereEq("user_id", uid).
			WhereGe("created_at", cutoff).
			Get(ctx)
		if err != nil {
			return totalCreated, fmt.Errorf("query recent notifications for user %d: %w", uid, err)
		}

		seen := make(map[notificationKey]bool, len(recent))
		for _, item := range recent {
			if item.TaskID != nil {
				seen[notificationKey{taskID: *item.TaskID, kind: item.Kind}] = true
			}
		}

		var overdueItems []mails.TaskReminderItem
		var dueSoonItems []mails.TaskReminderItem
		createdForUser := 0

		for _, task := range tasksByUser[uid] {
			if task.DueDate == nil {
				continue
			}

			dueStr := *task.DueDate
			kind := models.NotificationKindDueSoon
			title := fmt.Sprintf("Task due soon: %s", task.Title)
			body := fmt.Sprintf("Scheduled for %s (%s priority).", dueStr, task.Priority)

			if dueStr < todayStr {
				kind = models.NotificationKindOverdue
				title = fmt.Sprintf("Overdue task: %s", task.Title)
				body = fmt.Sprintf("Was due on %s (%s priority).", dueStr, task.Priority)
			} else if dueStr == todayStr {
				body = fmt.Sprintf("Due today (%s · %s priority).", dueStr, task.Priority)
			}

			if seen[notificationKey{taskID: task.ID, kind: kind}] {
				continue
			}

			actionURL := fmt.Sprintf("/dashboard?task=%d", task.ID)
			taskID := task.ID
			record := models.Notification{
				UserID:    uid,
				TaskID:    &taskID,
				Kind:      kind,
				Title:     title,
				Body:      body,
				ActionURL: &actionURL,
			}
			if err := model.Create(ctx, &record); err != nil {
				return totalCreated, fmt.Errorf("create notification for task %d: %w", task.ID, err)
			}

			seen[notificationKey{taskID: task.ID, kind: kind}] = true
			createdForUser++
			totalCreated++

			mailItem := mails.TaskReminderItem{
				ID:       task.ID,
				Title:    task.Title,
				DueDate:  dueStr,
				Priority: task.Priority,
			}
			if kind == models.NotificationKindOverdue {
				overdueItems = append(overdueItems, mailItem)
			} else {
				dueSoonItems = append(dueSoonItems, mailItem)
			}
		}

		if createdForUser == 0 {
			continue
		}

		if err := mail.To(user).Send(ctx, mails.TaskDueReminder{
			UserName:     user.Name,
			OverdueTasks: overdueItems,
			DueSoonTasks: dueSoonItems,
			DashboardURL: dashboardURL,
		}); err != nil {
			return totalCreated, fmt.Errorf("send task reminder email to user %d: %w", uid, err)
		}

		_ = event.Dispatch(ctx, events.WorkspaceUpdated{
			UserID: uid,
			Entity: "notification",
			Action: "created",
		})
	}

	return totalCreated, nil
}
