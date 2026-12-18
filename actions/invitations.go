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

func AcceptProjectInvitation(ctx context.Context, inv *models.ProjectInvitation, user *models.User, broadcastCtx context.Context) error {
	project, err := model.Find[models.Project](ctx, inv.ProjectID)
	if err != nil {
		return err
	}

	now := date.Now(ctx)

	if project.UserID != user.ID {
		exists, err := model.Query[models.ProjectMember]().
			WhereEq("project_id", project.ID).
			WhereEq("user_id", user.ID).
			Exists(ctx)
		if err != nil {
			return err
		}
		if !exists {
			member := models.ProjectMember{
				ProjectID: project.ID,
				UserID:    user.ID,
				Role:      inv.Role,
			}
			if err := model.Create(ctx, &member); err != nil {
				return err
			}
		}
	}

	if err := model.Update(ctx, inv, db.Values{"accepted_at": now}); err != nil {
		return err
	}

	projectID := project.ID
	if err := event.Dispatch(ctx, events.ActivityRecorded{
		UserID:       user.ID,
		ProjectID:    &projectID,
		Action:       "member.invitation_accepted",
		SubjectType:  "member",
		SubjectTitle: user.Name,
		Details:      fmt.Sprintf("Joined %s as %s via invitation link", project.Name, inv.Role),
	}); err != nil {
		return err
	}

	participants, err := models.ProjectParticipantIDs(ctx, project.ID)
	if err == nil && len(participants) > 0 && broadcastCtx != nil {
		return BroadcastWorkspaceSync(broadcastCtx, participants, "project_member", "created")
	}

	return nil
}

func AutoAcceptInvitationsForUser(ctx context.Context, user *models.User) error {
	now := date.Now(ctx)
	pending, err := model.Query[models.ProjectInvitation]().
		WhereEq("email", user.Email).
		WhereNull("accepted_at").
		WhereGt("expires_at", now).
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return err
	}

	for i := range pending {
		if err := AcceptProjectInvitation(ctx, &pending[i], user, ctx); err != nil {
			return err
		}
	}

	return nil
}
