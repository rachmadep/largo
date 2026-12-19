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

const (
	RecurrenceDaily   = "daily"
	RecurrenceWeekly  = "weekly"
	RecurrenceMonthly = "monthly"
)

var RecurrenceRules = []string{RecurrenceDaily, RecurrenceWeekly, RecurrenceMonthly}

func ComputeNextRecurrenceDate(baseDate, rule string, interval int) string {
	if interval < 1 {
		interval = 1
	}
	parsed, err := time.Parse("2006-01-02", baseDate)
	if err != nil {
		parsed = time.Now().UTC()
	}
	switch rule {
	case RecurrenceDaily:
		return parsed.AddDate(0, 0, interval).Format("2006-01-02")
	case RecurrenceWeekly:
		return parsed.AddDate(0, 0, 7*interval).Format("2006-01-02")
	case RecurrenceMonthly:
		return parsed.AddDate(0, interval, 0).Format("2006-01-02")
	default:
		return ""
	}
}

type Task struct {
	model.Model

	ID                 int64     `json:"id" search:"filterable,sortable"`
	UserID             int64     `json:"user_id" search:"filterable"`
	ProjectID          *int64    `json:"project_id" search:"filterable"`
	AssigneeID         *int64    `json:"assignee_id"`
	Title              string    `json:"title" search:"text,weight=2"`
	Description        *string   `json:"description" search:"fulltext"`
	Status             string    `json:"status" db:",default"`
	Priority           string    `json:"priority" db:",default"`
	DueDate            *string   `json:"due_date"`
	RecurrenceRule     *string   `json:"recurrence_rule"`
	RecurrenceInterval int       `json:"recurrence_interval" db:",default"`
	NextRecurrenceAt   *string   `json:"next_recurrence_at"`
	RecurrenceParentID *int64    `json:"recurrence_parent_id"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at" search:"sortable"`

	User        *User        `json:"user,omitzero" model:"belongs_to"`
	Project     *Project     `json:"project,omitzero" model:"belongs_to"`
	Assignee    *User        `json:"assignee,omitzero" model:"belongs_to"`
	Labels      []Label      `json:"labels,omitzero" model:"belongs_to_many"`
	Subtasks    []Subtask    `json:"subtasks,omitzero" model:"has_many"`
	Comments    []Comment    `json:"comments,omitzero" model:"has_many"`
	Attachments []Attachment `json:"attachments,omitzero" model:"has_many"`
	TimeEntries []TimeEntry  `json:"time_entries,omitzero" model:"has_many"`
}

func ViewTask(task *Task) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		if user.ID == task.UserID {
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

func UpdateTask(task *Task) auth.Ability[User] {
	return ViewTask(task)
}

func DeleteTask(task *Task) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		if user.ID == task.UserID {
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
