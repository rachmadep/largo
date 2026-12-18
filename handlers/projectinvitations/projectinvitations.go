package projectinvitations

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/broadcast"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type InvitationSummary struct {
	Token       string `json:"token"`
	Email       string `json:"email"`
	Role        string `json:"role"`
	ExpiresAt   string `json:"expires_at"`
	ProjectID   int64  `json:"project_id"`
	ProjectName string `json:"project_name"`
	ProjectClr  string `json:"project_color"`
	InviterName string `json:"inviter_name"`
	Valid       bool   `json:"valid"`
	Expired     bool   `json:"expired"`
	Accepted    bool   `json:"accepted"`
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func Show(r *web.Request) *web.Response {
	token := r.PathValue("token")
	sum := hashToken(token)

	inv, err := model.Query[models.ProjectInvitation]().
		WhereEq("token_hash", sum).
		With("project", "inviter").
		First(r)
	if err != nil {
		if db.IsNotFound(err) {
			return inertia.Render("Invitations/Show", inertia.Props{
				"invitation": InvitationSummary{Token: token, Valid: false},
			})
		}
		return web.Fail(err)
	}

	now := date.Now(r)
	expired := inv.IsExpired(now)
	accepted := inv.IsAccepted()
	projectName := "Largo Project"
	projectClr := "indigo"
	if inv.Project != nil {
		projectName = inv.Project.Name
		projectClr = inv.Project.Color
	}
	inviterName := "A teammate"
	if inv.Inviter != nil {
		inviterName = inv.Inviter.Name
	}

	return inertia.Render("Invitations/Show", inertia.Props{
		"invitation": InvitationSummary{
			Token:       token,
			Email:       inv.Email,
			Role:        inv.Role,
			ExpiresAt:   inv.ExpiresAt.Format("Jan 2, 2006"),
			ProjectID:   inv.ProjectID,
			ProjectName: projectName,
			ProjectClr:  projectClr,
			InviterName: inviterName,
			Valid:       !expired && !accepted,
			Expired:     expired,
			Accepted:    accepted,
		},
	})
}

func Accept(r *web.Request) *web.Response {
	token := r.PathValue("token")
	sum := hashToken(token)

	inv, err := model.Query[models.ProjectInvitation]().
		WhereEq("token_hash", sum).
		First(r)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}

	if inv.IsAccepted() || inv.IsExpired(date.Now(r)) {
		inertia.Flash(r, "toast", "This invitation is no longer valid.")
		return web.RedirectRoute("invitations.show", token)
	}

	user := models.CurrentUser(r)
	if err := actions.AcceptProjectInvitation(r, &inv, user, broadcast.ToOthers(r)); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Invitation accepted! Welcome to the project.")

	return web.Redirect(fmt.Sprintf("/dashboard?project_id=%d", inv.ProjectID))
}

func Destroy(r *web.Request) *web.Response {
	project, err := model.FromRoute[models.Project](r)
	if err != nil {
		return web.Fail(err)
	}

	invitation, err := model.Related[models.ProjectInvitation](&project, "invitations").FromRoute(r, "invitation")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.RevokeProjectInvitation(&project, &invitation)); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &invitation); err != nil {
		return web.Fail(err)
	}

	participants, err := models.ProjectParticipantIDs(r, project.ID)
	if err == nil && len(participants) > 0 {
		if bErr := actions.BroadcastWorkspaceSync(broadcast.ToOthers(r), participants, "project_invitation", "deleted"); bErr != nil {
			return web.Fail(bErr)
		}
	}

	inertia.Flash(r, "toast", "Pending invitation revoked.")

	return web.Back()
}
