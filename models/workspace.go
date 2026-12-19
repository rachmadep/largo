package models

import (
	"context"
	"slices"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

const (
	WorkspaceRoleOwner  = "owner"
	WorkspaceRoleAdmin  = "admin"
	WorkspaceRoleMember = "member"
)

type Workspace struct {
	model.Model

	ID        int64     `json:"id"`
	OwnerID   int64     `json:"owner_id"`
	Name      string    `json:"name"`
	Slug      string    `json:"slug"`
	Color     string    `json:"color" db:",default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Owner   *User             `json:"owner,omitzero" model:"belongs_to"`
	Members []WorkspaceMember `json:"members,omitzero" model:"has_many"`
}

type WorkspaceMember struct {
	model.Model

	ID          int64     `json:"id"`
	WorkspaceID int64     `json:"workspace_id"`
	UserID      int64     `json:"user_id"`
	Role        string    `json:"role" db:",default"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	Workspace *Workspace `json:"workspace,omitzero" model:"belongs_to"`
	User      *User      `json:"user,omitzero" model:"belongs_to"`
}

func AccessibleWorkspaceIDs(ctx context.Context, userID int64) ([]int64, error) {
	owned, err := model.Query[Workspace]().WhereEq("owner_id", userID).Get(ctx)
	if err != nil {
		return nil, err
	}
	memberships, err := model.Query[WorkspaceMember]().WhereEq("user_id", userID).Get(ctx)
	if err != nil {
		return nil, err
	}

	ids := make([]int64, 0, len(owned)+len(memberships))
	for _, w := range owned {
		if !slices.Contains(ids, w.ID) {
			ids = append(ids, w.ID)
		}
	}
	for _, m := range memberships {
		if !slices.Contains(ids, m.WorkspaceID) {
			ids = append(ids, m.WorkspaceID)
		}
	}
	return ids, nil
}

func AccessibleWorkspaces(ctx context.Context, userID int64) ([]Workspace, error) {
	ids, err := AccessibleWorkspaceIDs(ctx, userID)
	if err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return []Workspace{}, nil
	}
	return model.Query[Workspace]().
		WhereIn("id", ids).
		OrderBy("name").
		OrderBy("id").
		Get(ctx)
}

func CanAccessWorkspaceID(ctx context.Context, workspaceID, userID int64) (bool, error) {
	ws, err := model.Find[Workspace](ctx, workspaceID)
	if err != nil {
		if db.IsNotFound(err) {
			return false, nil
		}
		return false, err
	}
	if ws.OwnerID == userID {
		return true, nil
	}
	return model.Query[WorkspaceMember]().
		WhereEq("workspace_id", workspaceID).
		WhereEq("user_id", userID).
		Exists(ctx)
}

func CanManageWorkspaceID(ctx context.Context, workspaceID, userID int64) (bool, error) {
	ws, err := model.Find[Workspace](ctx, workspaceID)
	if err != nil {
		if db.IsNotFound(err) {
			return false, nil
		}
		return false, err
	}
	if ws.OwnerID == userID {
		return true, nil
	}
	return model.Query[WorkspaceMember]().
		WhereEq("workspace_id", workspaceID).
		WhereEq("user_id", userID).
		WhereEq("role", WorkspaceRoleAdmin).
		Exists(ctx)
}

func ViewWorkspace(ws *Workspace) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		allowed, err := CanAccessWorkspaceID(ctx, ws.ID, user.ID)
		if err != nil {
			return err
		}
		return auth.Allow(allowed)
	}
}

func ManageWorkspace(ws *Workspace) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		allowed, err := CanManageWorkspaceID(ctx, ws.ID, user.ID)
		if err != nil {
			return err
		}
		return auth.Allow(allowed)
	}
}

func DeleteWorkspace(ws *Workspace) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(ws.OwnerID == user.ID)
	}
}
