package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

const (
	ExportStatusQueued     = "queued"
	ExportStatusProcessing = "processing"
	ExportStatusCompleted  = "completed"
	ExportStatusFailed     = "failed"
)

const (
	ExportFormatCSV  = "csv"
	ExportFormatJSON = "json"
)

type WorkspaceExport struct {
	model.Model

	ID            int64      `json:"id"`
	UserID        int64      `json:"user_id"`
	ProjectID     *int64     `json:"project_id"`
	Format        string     `json:"format"`
	Status        string     `json:"status" db:",default"`
	WorkflowRunID *string    `json:"workflow_run_id"`
	FilePath      *string    `json:"-"`
	FileName      *string    `json:"file_name"`
	TaskCount     int        `json:"task_count" db:",default"`
	ErrorMessage  *string    `json:"error_message"`
	CompletedAt   *time.Time `json:"completed_at"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`

	Project *Project `json:"project,omitzero" model:"belongs_to"`
	User    *User    `json:"user,omitzero" model:"belongs_to"`
}

func ViewWorkspaceExport(exp *WorkspaceExport) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.ID == exp.UserID)
	}
}
