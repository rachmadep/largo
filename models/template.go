package models

import (
	"context"
	"encoding/json"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

const (
	TemplateKindTask    = "task"
	TemplateKindProject = "project"
)

type TemplateTaskSpec struct {
	Title       string   `json:"title"`
	Description string   `json:"description,omitempty"`
	Priority    string   `json:"priority,omitempty"`
	Subtasks    []string `json:"subtasks,omitempty"`
}

type TemplatePayload struct {
	Subtasks []string           `json:"subtasks,omitempty"`
	Tasks    []TemplateTaskSpec `json:"tasks,omitempty"`
}

type Template struct {
	model.Model

	ID             int64     `json:"id"`
	UserID         int64     `json:"user_id"`
	Kind           string    `json:"kind"`
	Name           string    `json:"name"`
	Description    *string   `json:"description"`
	Color          string    `json:"color" db:",default"`
	Priority       string    `json:"priority" db:",default"`
	RecurrenceRule *string   `json:"recurrence_rule"`
	PayloadJSON    string    `json:"-"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func (t Template) ParsePayload() TemplatePayload {
	var p TemplatePayload
	if t.PayloadJSON == "" {
		return p
	}
	_ = json.Unmarshal([]byte(t.PayloadJSON), &p)
	return p
}

func ManageTemplate(tpl *Template) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.ID == tpl.UserID)
	}
}
