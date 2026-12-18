package listeners

import (
	"context"

	"app/actions"
	"app/events"
	"app/models"
)

func InvalidateCacheOnActivity(ctx context.Context, e events.ActivityRecorded) error {
	userIDs := []int64{e.UserID}
	if e.ProjectID != nil {
		if participants, err := models.ProjectParticipantIDs(ctx, *e.ProjectID); err == nil {
			userIDs = append(userIDs, participants...)
		}
	}

	actions.InvalidateWorkspaceCache(ctx, userIDs...)
	return nil
}

func InvalidateCacheOnWorkspaceSync(ctx context.Context, e events.WorkspaceUpdated) error {
	if e.UserID > 0 {
		actions.InvalidateWorkspaceCache(ctx, e.UserID)
	}
	return nil
}
