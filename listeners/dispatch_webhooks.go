package listeners

import (
	"context"

	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/events"
	"app/jobs"
	"app/models"
)

func DispatchProjectWebhooks(ctx context.Context, e events.ActivityRecorded) error {
	if e.ProjectID == nil {
		return nil
	}

	webhooks, err := model.Query[models.Webhook]().
		WhereEq("project_id", *e.ProjectID).
		WhereEq("active", true).
		Get(ctx)
	if err != nil {
		return err
	}

	if len(webhooks) == 0 {
		return nil
	}

	payload := map[string]any{
		"user_id":       e.UserID,
		"project_id":    *e.ProjectID,
		"action":        e.Action,
		"subject_type":  e.SubjectType,
		"subject_title": e.SubjectTitle,
		"details":       e.Details,
	}
	if e.TaskID != nil {
		payload["task_id"] = *e.TaskID
	}

	for _, wh := range webhooks {
		if !wh.SubscribesTo(e.Action) {
			continue
		}
		if _, err := queue.Dispatch(ctx, jobs.DeliverWebhook{
			WebhookID: wh.ID,
			Event:     e.Action,
			Payload:   payload,
		}); err != nil {
			return err
		}
	}

	return nil
}
