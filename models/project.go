package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

var ProjectColors = []string{"indigo", "emerald", "amber", "rose", "sky", "violet", "zinc"}

type Project struct {
	model.Model

	ID          int64     `json:"id"`
	UserID      int64     `json:"user_id"`
	Name        string    `json:"name"`
	Description *string   `json:"description"`
	Color       string    `json:"color" db:",default"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	User       *User  `json:"user,omitzero" model:"belongs_to"`
	Tasks      []Task `json:"tasks,omitzero" model:"has_many"`
	TasksCount *int   `json:"tasks_count,omitzero" model:"count"`
}

func UpdateProject(project *Project) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.ID == project.UserID)
	}
}

func DeleteProject(project *Project) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.ID == project.UserID)
	}
}
