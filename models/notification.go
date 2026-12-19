package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

const (
	NotificationKindOverdue        = "task_overdue"
	NotificationKindDueSoon        = "task_due_soon"
	NotificationKindProjectInvited = "project_invited"
	NotificationKindTaskAssigned   = "task_assigned"
	NotificationKindExportReady    = "export_ready"
	NotificationKindSprintRollover = "sprint_rollover"
	NotificationKindCommentMention = "comment_mention"
)

type Notification struct {
	model.Model

	ID        int64      `json:"id"`
	UserID    int64      `json:"user_id"`
	TaskID    *int64     `json:"task_id"`
	Kind      string     `json:"kind"`
	Title     string     `json:"title"`
	Body      string     `json:"body"`
	ActionURL *string    `json:"action_url"`
	ReadAt    *time.Time `json:"read_at"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`

	Task *Task `json:"task,omitzero" model:"belongs_to"`
}

func ManageNotification(n *Notification) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.ID == n.UserID)
	}
}
