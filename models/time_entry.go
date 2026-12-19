package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

type TimeEntry struct {
	model.Model

	ID              int64      `json:"id"`
	TaskID          int64      `json:"task_id"`
	UserID          int64      `json:"user_id"`
	StartedAt       time.Time  `json:"started_at"`
	EndedAt         *time.Time `json:"ended_at"`
	DurationSeconds int        `json:"duration_seconds" db:",default"`
	Note            *string    `json:"note"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`

	Task *Task `json:"task,omitzero" model:"belongs_to"`
	User *User `json:"user,omitzero" model:"belongs_to"`
}

func ManageTimeEntry(task *Task, entry *TimeEntry) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		if entry.TaskID != task.ID {
			return auth.DenyAsNotFound()
		}
		if entry.UserID == user.ID || task.UserID == user.ID {
			return auth.Allow(true)
		}
		if task.ProjectID == nil {
			return auth.Allow(false)
		}
		allowed, err := CanManageProjectID(ctx, *task.ProjectID, user.ID)
		if err != nil {
			return err
		}
		return auth.Allow(allowed)
	}
}
