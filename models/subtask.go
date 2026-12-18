package models

import (
	"time"

	"go.laravel.com/model"
)

type Subtask struct {
	model.Model

	ID        int64     `json:"id"`
	TaskID    int64     `json:"task_id"`
	Title     string    `json:"title"`
	Completed bool      `json:"completed" db:",default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Task *Task `json:"task,omitzero" model:"belongs_to"`
}
