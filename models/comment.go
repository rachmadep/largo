package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

type Comment struct {
	model.Model

	ID        int64     `json:"id" search:"filterable,sortable"`
	TaskID    int64     `json:"task_id" search:"filterable"`
	UserID    int64     `json:"user_id"`
	Body      string    `json:"body" search:"fulltext"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Task *Task `json:"task,omitzero" model:"belongs_to"`
	User *User `json:"user,omitzero" model:"belongs_to"`
}

func DeleteComment(task *Task, comment *Comment) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		if comment.TaskID != task.ID {
			return auth.DenyAsNotFound()
		}
		if user.ID == comment.UserID || user.ID == task.UserID {
			return auth.Allow(true)
		}
		if task.ProjectID == nil {
			return auth.Allow(false)
		}
		allowed, err := CanAccessProjectID(ctx, *task.ProjectID, user.ID)
		if err != nil {
			return err
		}
		return auth.Allow(allowed)
	}
}
