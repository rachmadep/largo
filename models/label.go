package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

type Label struct {
	model.Model

	ID        int64     `json:"id"`
	ProjectID int64     `json:"project_id"`
	Name      string    `json:"name"`
	Color     string    `json:"color" db:",default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Project *Project `json:"project,omitzero" model:"belongs_to"`
	Tasks   []Task   `json:"tasks,omitzero" model:"belongs_to_many"`
}

func ManageLabels(project *Project) auth.Ability[User] {
	return UpdateProject(project)
}

func ManageLabel(project *Project, label *Label) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		if label.ProjectID != project.ID {
			return auth.DenyAsNotFound()
		}
		allowed, err := CanManageProjectID(ctx, project.ID, user.ID)
		if err != nil {
			return err
		}
		return auth.Allow(allowed)
	}
}
