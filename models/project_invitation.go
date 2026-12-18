package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

type ProjectInvitation struct {
	model.Model

	ID         int64      `json:"id"`
	ProjectID  int64      `json:"project_id"`
	InviterID  int64      `json:"inviter_id"`
	Email      string     `json:"email"`
	Role       string     `json:"role" db:",default"`
	TokenHash  string     `json:"-"`
	ExpiresAt  time.Time  `json:"expires_at"`
	AcceptedAt *time.Time `json:"accepted_at"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`

	Project *Project `json:"project,omitzero" model:"belongs_to"`
	Inviter *User    `json:"inviter,omitzero" model:"belongs_to,foreign_key=inviter_id"`
}

func (i ProjectInvitation) IsExpired(now time.Time) bool {
	return !now.Before(i.ExpiresAt)
}

func (i ProjectInvitation) IsAccepted() bool {
	return i.AcceptedAt != nil
}

func RevokeProjectInvitation(project *Project, invitation *ProjectInvitation) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		if invitation.ProjectID != project.ID {
			return auth.DenyAsNotFound()
		}
		allowed, err := CanManageProjectID(ctx, project.ID, user.ID)
		if err != nil {
			return err
		}
		return auth.Allow(allowed)
	}
}
