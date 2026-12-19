package models

import (
	"context"
	"slices"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

var WebhookEvents = []string{
	"*",
	"task.created",
	"task.updated",
	"task.deleted",
	"task.status_changed",
	"comment.created",
	"project.updated",
	"member.added",
	"member.removed",
	"label.created",
	"label.deleted",
	"export.completed",
}

type Webhook struct {
	model.Model

	ID        int64     `json:"id"`
	ProjectID int64     `json:"project_id"`
	UserID    int64     `json:"user_id"`
	Name      string    `json:"name"`
	URL       string    `json:"url"`
	Secret    string    `json:"-"`
	Events    string    `json:"events"`
	Active    bool      `json:"active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Project    *Project          `json:"project,omitzero" model:"belongs_to"`
	Deliveries []WebhookDelivery `json:"deliveries,omitzero" model:"has_many"`
}

func (w Webhook) EventList() []string {
	parts := strings.Split(w.Events, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		trimmed := strings.TrimSpace(p)
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func (w Webhook) SubscribesTo(eventName string) bool {
	if !w.Active {
		return false
	}
	events := w.EventList()
	return slices.Contains(events, "*") || slices.Contains(events, eventName)
}

type WebhookDelivery struct {
	model.Model

	ID             int64     `json:"id"`
	WebhookID      int64     `json:"webhook_id"`
	Event          string    `json:"event"`
	StatusCode     *int      `json:"status_code"`
	Success        bool      `json:"success"`
	DurationMs     int       `json:"duration_ms"`
	RequestPayload string    `json:"request_payload"`
	ResponseBody   *string   `json:"response_body"`
	ErrorMessage   *string   `json:"error_message"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`

	Webhook *Webhook `json:"webhook,omitzero" model:"belongs_to"`
}

func ManageWebhooks(project *Project) auth.Ability[User] {
	return UpdateProject(project)
}

func ManageWebhook(webhook *Webhook) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		allowed, err := CanManageProjectID(ctx, webhook.ProjectID, user.ID)
		if err != nil {
			return err
		}
		return auth.Allow(allowed)
	}
}
