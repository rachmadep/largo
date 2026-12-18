package projectmembers

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/broadcast"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/inertia"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/urls"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/events"
	"app/mails"
	"app/models"
)

type InviteMember struct {
	Email string `json:"email" transform:"lowercase"`
	Role  string `json:"role"`

	project     models.Project
	invitedUser *models.User
}

func (f *InviteMember) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Bail, rule.Required, rule.Email, rule.Max(255), rule.Func(func(ctx context.Context, field validation.Field) error {
			user, err := model.Query[models.User]().WhereEq("email", f.Email).First(ctx)
			if err != nil {
				if db.IsNotFound(err) {
					return nil
				}
				return err
			}

			if user.ID == f.project.UserID {
				return field.Fail("The project owner is already part of this project.")
			}

			existingCount, err := model.Query[models.ProjectMember]().
				WhereEq("project_id", f.project.ID).
				WhereEq("user_id", user.ID).
				Count(ctx)
			if err != nil {
				return err
			}
			if existingCount > 0 {
				return field.Fail("This user is already a member of the project.")
			}

			f.invitedUser = &user
			return nil
		})),
		rule.Field(&f.Role, rule.In(models.ProjectRoles...)),
	)
}

type UpdateMember struct {
	Role string `json:"role"`
}

func (f *UpdateMember) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Role, rule.Required, rule.In(models.ProjectRoles...)),
	)
}

func Store(r *web.Request) *web.Response {
	project, err := model.FromRoute[models.Project](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageProjectMembers(&project)); err != nil {
		return web.Fail(err)
	}

	form := InviteMember{project: project}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	role := form.Role
	if role == "" {
		role = models.ProjectRoleMember
	}

	actor := models.CurrentUser(r)

	if form.invitedUser == nil {
		return storePendingInvitation(r, &project, actor, form.Email, role)
	}

	invitedUser := *form.invitedUser
	member := models.ProjectMember{
		ProjectID: project.ID,
		UserID:    invitedUser.ID,
		Role:      role,
	}
	if err := model.Create(r, &member); err != nil {
		return web.Fail(err)
	}

	actionURL := fmt.Sprintf("/dashboard?project_id=%d", project.ID)
	notif := models.Notification{
		UserID:    invitedUser.ID,
		Kind:      models.NotificationKindProjectInvited,
		Title:     fmt.Sprintf("Invited to %s", project.Name),
		Body:      fmt.Sprintf("%s added you as %s.", actor.Name, role),
		ActionURL: &actionURL,
	}
	if err := model.Create(r, &notif); err != nil {
		return web.Fail(err)
	}

	projectID := project.ID
	if err := event.Dispatch(r, events.ActivityRecorded{
		UserID:       actor.ID,
		ProjectID:    &projectID,
		Action:       "member.invited",
		SubjectType:  "member",
		SubjectTitle: invitedUser.Name,
		Details:      fmt.Sprintf("Invited to %s as %s", project.Name, role),
	}); err != nil {
		return web.Fail(err)
	}

	participants, err := models.ProjectParticipantIDs(r, project.ID)
	if err == nil {
		if bErr := actions.BroadcastWorkspaceSync(broadcast.ToOthers(r), participants, "project_member", "created"); bErr != nil {
			return web.Fail(bErr)
		}
	}

	inertia.Flash(r, "toast", fmt.Sprintf("%s added to %s.", invitedUser.Name, project.Name))

	return web.Back()
}

func storePendingInvitation(r *web.Request, project *models.Project, actor *models.User, email, role string) *web.Response {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return web.Fail(err)
	}
	plainToken := hex.EncodeToString(raw)
	sum := sha256.Sum256([]byte(plainToken))
	tokenHash := hex.EncodeToString(sum[:])

	now := date.Now(r)
	expiresAt := now.Add(7 * 24 * time.Hour)

	existing, err := model.Query[models.ProjectInvitation]().
		WhereEq("project_id", project.ID).
		WhereEq("email", email).
		WhereNull("accepted_at").
		First(r)
	if err != nil && !db.IsNotFound(err) {
		return web.Fail(err)
	}

	if err == nil {
		if err := model.Update(r, &existing, db.Values{
			"inviter_id": actor.ID,
			"role":       role,
			"token_hash": tokenHash,
			"expires_at": expiresAt,
		}); err != nil {
			return web.Fail(err)
		}
	} else {
		inv := models.ProjectInvitation{
			ProjectID: project.ID,
			InviterID: actor.ID,
			Email:     email,
			Role:      role,
			TokenHash: tokenHash,
			ExpiresAt: expiresAt,
		}
		if err := model.Create(r, &inv); err != nil {
			return web.Fail(err)
		}
	}

	acceptURL := urls.To(r, "/invitations/"+plainToken)
	if err := mail.To(mail.Addr(email)).Queue(r, mails.ProjectInvitation{
		ProjectName: project.Name,
		InviterName: actor.Name,
		Role:        role,
		AcceptURL:   acceptURL,
		ExpiresAt:   expiresAt.Format("Jan 2, 2006"),
	}); err != nil {
		return web.Fail(err)
	}

	projectID := project.ID
	if err := event.Dispatch(r, events.ActivityRecorded{
		UserID:       actor.ID,
		ProjectID:    &projectID,
		Action:       "member.invitation_sent",
		SubjectType:  "invitation",
		SubjectTitle: email,
		Details:      fmt.Sprintf("Sent invite link for %s as %s", project.Name, role),
	}); err != nil {
		return web.Fail(err)
	}

	participants, err := models.ProjectParticipantIDs(r, project.ID)
	if err == nil {
		if bErr := actions.BroadcastWorkspaceSync(broadcast.ToOthers(r), participants, "project_invitation", "created"); bErr != nil {
			return web.Fail(bErr)
		}
	}

	inertia.Flash(r, "invite_url", acceptURL)
	inertia.Flash(r, "toast", fmt.Sprintf("Invitation link sent to %s.", email))

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	project, err := model.FromRoute[models.Project](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageProjectMembers(&project)); err != nil {
		return web.Fail(err)
	}

	member, err := model.Related[models.ProjectMember](&project, "members").FromRoute(r, "member")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateMember]()
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &member, db.Values{
		"role": form.Role,
	}); err != nil {
		return web.Fail(err)
	}

	targetUser, _ := model.Find[models.User](r, member.UserID)
	subjectTitle := fmt.Sprintf("User #%d", member.UserID)
	if targetUser.ID > 0 {
		subjectTitle = targetUser.Name
	}
	projectID := project.ID
	if err := event.Dispatch(r, events.ActivityRecorded{
		UserID:       models.CurrentUser(r).ID,
		ProjectID:    &projectID,
		Action:       "member.updated",
		SubjectType:  "member",
		SubjectTitle: subjectTitle,
		Details:      fmt.Sprintf("Updated role in %s to %s", project.Name, form.Role),
	}); err != nil {
		return web.Fail(err)
	}

	participants, err := models.ProjectParticipantIDs(r, project.ID)
	if err == nil {
		if bErr := actions.BroadcastWorkspaceSync(broadcast.ToOthers(r), participants, "project_member", "updated"); bErr != nil {
			return web.Fail(bErr)
		}
	}

	inertia.Flash(r, "toast", "Member role updated.")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	project, err := model.FromRoute[models.Project](r)
	if err != nil {
		return web.Fail(err)
	}

	member, err := model.Related[models.ProjectMember](&project, "members").FromRoute(r, "member")
	if err != nil {
		return web.Fail(err)
	}

	currentUser := models.CurrentUser(r)
	isSelf := member.UserID == currentUser.ID
	if !isSelf {
		if err := auth.Authorize(r, models.ManageProjectMembers(&project)); err != nil {
			return web.Fail(err)
		}
	}

	participants, _ := models.ProjectParticipantIDs(r, project.ID)

	if _, err := model.Query[models.Task]().
		WhereEq("project_id", project.ID).
		WhereEq("assignee_id", member.UserID).
		Update(r, db.Values{"assignee_id": nil}); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &member); err != nil {
		return web.Fail(err)
	}

	removedUser, _ := model.Find[models.User](r, member.UserID)
	subjectTitle := fmt.Sprintf("User #%d", member.UserID)
	if removedUser.ID > 0 {
		subjectTitle = removedUser.Name
	}
	projectID := project.ID
	actionName := "member.removed"
	if isSelf {
		actionName = "member.left"
	}
	if err := event.Dispatch(r, events.ActivityRecorded{
		UserID:       currentUser.ID,
		ProjectID:    &projectID,
		Action:       actionName,
		SubjectType:  "member",
		SubjectTitle: subjectTitle,
		Details:      fmt.Sprintf("Project: %s", project.Name),
	}); err != nil {
		return web.Fail(err)
	}

	if len(participants) > 0 {
		if bErr := actions.BroadcastWorkspaceSync(broadcast.ToOthers(r), participants, "project_member", "deleted"); bErr != nil {
			return web.Fail(bErr)
		}
	}

	if isSelf {
		inertia.Flash(r, "toast", fmt.Sprintf("You left %s.", project.Name))
		return web.RedirectRoute("projects.index")
	}

	inertia.Flash(r, "toast", "Member removed.")

	return web.Back()
}
