package models

import (
	"time"

	"go.laravel.com/model"
)

type ActivityLog struct {
	model.Model

	ID           int64     `json:"id"`
	UserID       int64     `json:"user_id"`
	ProjectID    *int64    `json:"project_id"`
	TaskID       *int64    `json:"task_id"`
	Action       string    `json:"action"`
	SubjectType  string    `json:"subject_type"`
	SubjectTitle string    `json:"subject_title"`
	Details      *string   `json:"details"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`

	User    *User    `json:"user,omitzero" model:"belongs_to"`
	Project *Project `json:"project,omitzero" model:"belongs_to"`
	Task    *Task    `json:"task,omitzero" model:"belongs_to"`
}
