package actions

import (
	"context"
	"fmt"

	"go.laravel.com/model"

	"app/models"
)

func NotifyTaskAssignee(ctx context.Context, assigneeID int64, actorName string, task *models.Task) error {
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
	return model.Create(ctx, &notif)
}
