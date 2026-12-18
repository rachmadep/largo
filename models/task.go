package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

const (
	TaskStatusTodo       = "todo"
	TaskStatusInProgress = "in_progress"
	TaskStatusDone       = "done"
)

const (
	TaskPriorityLow    = "low"
	TaskPriorityMedium = "medium"
	TaskPriorityHigh   = "high"
)

type Task struct {
	model.Model

	ID          int64     `json:"id"`
	UserID      int64     `json:"user_id"`
	ProjectID   *int64    `json:"project_id"`
	Title       string    `json:"title"`
	Description *string   `json:"description"`
	Status      string    `json:"status" db:",default"`
	Priority    string    `json:"priority" db:",default"`
	DueDate     *string   `json:"due_date"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	User        *User        `json:"user,omitzero" model:"belongs_to"`
	Project     *Project     `json:"project,omitzero" model:"belongs_to"`
	Subtasks    []Subtask    `json:"subtasks,omitzero" model:"has_many"`
	Comments    []Comment    `json:"comments,omitzero" model:"has_many"`
	Attachments []Attachment `json:"attachments,omitzero" model:"has_many"`
}

func ViewTask(task *Task) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.ID == task.UserID)
	}
}

func UpdateTask(task *Task) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.ID == task.UserID)
	}
}

func DeleteTask(task *Task) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.ID == task.UserID)
	}
}
