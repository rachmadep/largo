package models

import (
	"time"

	"go.laravel.com/model"
)

type Comment struct {
	model.Model

	ID        int64     `json:"id"`
	TaskID    int64     `json:"task_id"`
	UserID    int64     `json:"user_id"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Task *Task `json:"task,omitzero" model:"belongs_to"`
	User *User `json:"user,omitzero" model:"belongs_to"`
}
