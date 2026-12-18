package listeners

import (
	"context"

	"go.laravel.com/model"

	"app/events"
	"app/models"
)

func RecordActivity(ctx context.Context, e events.ActivityRecorded) error {
	var details *string
	if e.Details != "" {
		val := e.Details
		details = &val
	}

	entry := models.ActivityLog{
		UserID:       e.UserID,
		ProjectID:    e.ProjectID,
		TaskID:       e.TaskID,
		Action:       e.Action,
		SubjectType:  e.SubjectType,
		SubjectTitle: e.SubjectTitle,
		Details:      details,
	}

	return model.Create(ctx, &entry)
}
