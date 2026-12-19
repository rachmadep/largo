package models

import (
	"context"
	"slices"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

var ProjectColors = []string{"indigo", "emerald", "amber", "rose", "sky", "violet", "zinc"}

type Project struct {
	model.Model

	ID          int64     `json:"id" search:"filterable,sortable"`
	UserID      int64     `json:"user_id" search:"filterable"`
	WorkspaceID *int64    `json:"workspace_id" search:"filterable"`
	Name        string    `json:"name" search:"text,weight=2"`
	Description *string   `json:"description" search:"fulltext"`
	Color       string    `json:"color" db:",default"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" search:"sortable"`

	User        *User               `json:"user,omitzero" model:"belongs_to"`
	Workspace   *Workspace          `json:"workspace,omitzero" model:"belongs_to"`
	Members     []ProjectMember     `json:"members,omitzero" model:"has_many"`
	Invitations []ProjectInvitation `json:"invitations,omitzero" model:"has_many"`
	Labels      []Label             `json:"labels,omitzero" model:"has_many"`
	Tasks       []Task              `json:"tasks,omitzero" model:"has_many"`
	TasksCount  *int                `json:"tasks_count,omitzero" model:"count"`
}

func AccessibleProjectIDs(ctx context.Context, userID int64) ([]int64, error) {
	owned, err := model.Query[Project]().WhereEq("user_id", userID).Get(ctx)
	if err != nil {
		return nil, err
	}

	memberships, err := model.Query[ProjectMember]().WhereEq("user_id", userID).Get(ctx)
	if err != nil {
		return nil, err
	}

	wsIDs, err := AccessibleWorkspaceIDs(ctx, userID)
	if err != nil {
		return nil, err
	}
	var wsProjects []Project
	if len(wsIDs) > 0 {
		wsProjects, err = model.Query[Project]().WhereIn("workspace_id", wsIDs).Get(ctx)
		if err != nil {
			return nil, err
		}
	}

	ids := make([]int64, 0, len(owned)+len(memberships)+len(wsProjects))
	seen := make(map[int64]bool, len(owned)+len(memberships)+len(wsProjects))
	for _, p := range owned {
		if !seen[p.ID] {
			seen[p.ID] = true
			ids = append(ids, p.ID)
		}
	}
	for _, m := range memberships {
		if !seen[m.ProjectID] {
			seen[m.ProjectID] = true
			ids = append(ids, m.ProjectID)
		}
	}
	for _, p := range wsProjects {
		if !seen[p.ID] {
			seen[p.ID] = true
			ids = append(ids, p.ID)
		}
	}

	return ids, nil
}

func ScopedAccessibleProjectIDs(ctx context.Context, user *User) ([]int64, error) {
	if user.CurrentWorkspaceID == nil {
		return AccessibleProjectIDs(ctx, user.ID)
	}
	allowed, err := CanAccessWorkspaceID(ctx, *user.CurrentWorkspaceID, user.ID)
	if err != nil {
		return nil, err
	}
	if !allowed {
		return AccessibleProjectIDs(ctx, user.ID)
	}
	rows, err := model.Query[Project]().
		WhereEq("workspace_id", *user.CurrentWorkspaceID).
		Get(ctx)
	if err != nil {
		return nil, err
	}
	ids := make([]int64, 0, len(rows))
	for _, p := range rows {
		ids = append(ids, p.ID)
	}
	return ids, nil
}

func CanAccessProjectID(ctx context.Context, projectID, userID int64) (bool, error) {
	project, err := model.Find[Project](ctx, projectID)
	if err != nil {
		if db.IsNotFound(err) {
			return false, nil
		}
		return false, err
	}
	if project.UserID == userID {
		return true, nil
	}
	if project.WorkspaceID != nil {
		allowed, err := CanAccessWorkspaceID(ctx, *project.WorkspaceID, userID)
		if err != nil {
			return false, err
		}
		if allowed {
			return true, nil
		}
	}

	count, err := model.Query[ProjectMember]().
		WhereEq("project_id", projectID).
		WhereEq("user_id", userID).
		Count(ctx)
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

func CanManageProjectID(ctx context.Context, projectID, userID int64) (bool, error) {
	project, err := model.Find[Project](ctx, projectID)
	if err != nil {
		if db.IsNotFound(err) {
			return false, nil
		}
		return false, err
	}
	if project.UserID == userID {
		return true, nil
	}
	if project.WorkspaceID != nil {
		allowed, err := CanManageWorkspaceID(ctx, *project.WorkspaceID, userID)
		if err != nil {
			return false, err
		}
		if allowed {
			return true, nil
		}
	}

	count, err := model.Query[ProjectMember]().
		WhereEq("project_id", projectID).
		WhereEq("user_id", userID).
		WhereEq("role", ProjectRoleAdmin).
		Count(ctx)
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

func ProjectParticipantIDs(ctx context.Context, projectID int64) ([]int64, error) {
	project, err := model.Find[Project](ctx, projectID)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}

	members, err := model.Query[ProjectMember]().
		WhereEq("project_id", projectID).
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	ids := []int64{project.UserID}
	for _, m := range members {
		if !slices.Contains(ids, m.UserID) {
			ids = append(ids, m.UserID)
		}
	}

	return ids, nil
}

func ViewProject(project *Project) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		allowed, err := CanAccessProjectID(ctx, project.ID, user.ID)
		if err != nil {
			return err
		}
		return auth.Allow(allowed)
	}
}

func UpdateProject(project *Project) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		allowed, err := CanManageProjectID(ctx, project.ID, user.ID)
		if err != nil {
			return err
		}
		return auth.Allow(allowed)
	}
}

func ManageProjectMembers(project *Project) auth.Ability[User] {
	return UpdateProject(project)
}

func DeleteProject(project *Project) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.ID == project.UserID)
	}
}
