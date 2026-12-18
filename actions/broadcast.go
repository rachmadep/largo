package actions

import (
	"context"

	"go.laravel.com/event"

	"app/events"
	"app/models"
)

func BroadcastWorkspaceSync(ctx context.Context, userIDs []int64, entity, action string) error {
	seen := make(map[int64]bool, len(userIDs))
	for _, uid := range userIDs {
		if uid <= 0 || seen[uid] {
			continue
		}
		seen[uid] = true
		if err := event.Dispatch(ctx, events.WorkspaceUpdated{
			UserID: uid,
			Entity: entity,
			Action: action,
		}); err != nil {
			return err
		}
	}

	return nil
}

func BroadcastTaskSync(ctx context.Context, fallbackUserID int64, projectID *int64, entity, action string) error {
	if projectID == nil {
		return BroadcastWorkspaceSync(ctx, []int64{fallbackUserID}, entity, action)
	}

	participants, err := models.ProjectParticipantIDs(ctx, *projectID)
	if err != nil || len(participants) == 0 {
		participants = []int64{fallbackUserID}
	} else {
		participants = append(participants, fallbackUserID)
	}

	return BroadcastWorkspaceSync(ctx, participants, entity, action)
}
