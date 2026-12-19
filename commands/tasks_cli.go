package commands

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type TasksList struct {
	Email    string
	Status   string
	Priority string
	JSON     bool
}

func (*TasksList) Name() string        { return "tasks:list" }
func (*TasksList) Description() string { return "List accessible tasks for a Largo user" }

func (cmd *TasksList) Flags(flags *flag.FlagSet) {
	flags.StringVar(&cmd.Email, "email", "", "Workspace user email address")
	flags.StringVar(&cmd.Status, "status", "", "Filter by status (todo, in_progress, done)")
	flags.StringVar(&cmd.Priority, "priority", "", "Filter by priority (low, medium, high)")
	flags.BoolVar(&cmd.JSON, "json", false, "Output tasks as formatted JSON")
}

func (cmd *TasksList) Run(ctx context.Context, c *console.Console) error {
	email := strings.ToLower(strings.TrimSpace(cmd.Email))
	if email == "" {
		return fmt.Errorf("--email is required")
	}

	user, err := model.Query[models.User]().WhereEq("email", email).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return fmt.Errorf("user not found: %s", email)
		}
		return err
	}

	projectIDs, err := models.AccessibleProjectIDs(ctx, user.ID)
	if err != nil {
		return err
	}

	q := model.Query[models.Task]()
	if len(projectIDs) == 0 {
		q = q.WhereEq("user_id", user.ID)
	} else {
		q = q.WhereGroup(func(g *model.Builder[models.Task]) *model.Builder[models.Task] {
			return g.WhereEq("user_id", user.ID).
				OrWhereGroup(func(g *model.Builder[models.Task]) *model.Builder[models.Task] {
					return g.WhereIn("project_id", projectIDs)
				})
		})
	}

	if cmd.Status != "" {
		q = q.WhereEq("status", strings.TrimSpace(cmd.Status))
	}
	if cmd.Priority != "" {
		q = q.WhereEq("priority", strings.TrimSpace(cmd.Priority))
	}

	tasks, err := q.OrderByDesc("id").Get(ctx)
	if err != nil {
		return err
	}

	if cmd.JSON {
		out, err := json.MarshalIndent(tasks, "", "  ")
		if err != nil {
			return err
		}
		c.Line(string(out))
		return nil
	}

	if len(tasks) == 0 {
		c.Info("No matching tasks found.")
		return nil
	}

	for _, t := range tasks {
		due := "—"
		if t.DueDate != nil {
			due = *t.DueDate
		}
		c.Linef("#%d [%s] (%s) %s (due: %s)", t.ID, t.Status, t.Priority, t.Title, due)
	}
	c.Successf("Total: %d task(s)", len(tasks))
	return nil
}

type TasksCreate struct {
	Email    string
	Title    string
	Priority string
	Status   string
	Project  string
}

func (*TasksCreate) Name() string        { return "tasks:create" }
func (*TasksCreate) Description() string { return "Create a task in a Largo user's workspace" }

func (cmd *TasksCreate) Flags(flags *flag.FlagSet) {
	flags.StringVar(&cmd.Email, "email", "", "Workspace user email address")
	flags.StringVar(&cmd.Title, "title", "", "Task title")
	flags.StringVar(&cmd.Priority, "priority", models.TaskPriorityMedium, "Task priority (low, medium, high)")
	flags.StringVar(&cmd.Status, "status", models.TaskStatusTodo, "Task status (todo, in_progress, done)")
	flags.StringVar(&cmd.Project, "project", "", "Optional project ID or exact name")
}

func (cmd *TasksCreate) Run(ctx context.Context, c *console.Console) error {
	email := strings.ToLower(strings.TrimSpace(cmd.Email))
	title := strings.TrimSpace(cmd.Title)
	if email == "" {
		return fmt.Errorf("--email is required")
	}
	if title == "" {
		return fmt.Errorf("--title is required")
	}

	status := strings.TrimSpace(cmd.Status)
	if status == "" {
		status = models.TaskStatusTodo
	}
	validStatuses := []string{models.TaskStatusTodo, models.TaskStatusInProgress, models.TaskStatusDone}
	if !slices.Contains(validStatuses, status) {
		return fmt.Errorf("invalid status %q (expected todo, in_progress, or done)", status)
	}

	priority := strings.TrimSpace(cmd.Priority)
	if priority == "" {
		priority = models.TaskPriorityMedium
	}
	validPriorities := []string{models.TaskPriorityLow, models.TaskPriorityMedium, models.TaskPriorityHigh}
	if !slices.Contains(validPriorities, priority) {
		return fmt.Errorf("invalid priority %q (expected low, medium, or high)", priority)
	}

	user, err := model.Query[models.User]().WhereEq("email", email).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return fmt.Errorf("user not found: %s", email)
		}
		return err
	}

	var projectID *int64
	if ref := strings.TrimSpace(cmd.Project); ref != "" {
		accessible, err := models.AccessibleProjectIDs(ctx, user.ID)
		if err != nil {
			return err
		}
		if id, parseErr := strconv.ParseInt(ref, 10, 64); parseErr == nil {
			if !slices.Contains(accessible, id) {
				return fmt.Errorf("project #%d is not accessible to %s", id, email)
			}
			projectID = &id
		} else if len(accessible) > 0 {
			proj, err := model.Query[models.Project]().
				WhereIn("id", accessible).
				WhereEq("name", ref).
				First(ctx)
			if err != nil {
				if db.IsNotFound(err) {
					return fmt.Errorf("project not found: %s", ref)
				}
				return err
			}
			projectID = &proj.ID
		} else {
			return fmt.Errorf("project not found: %s", ref)
		}
	}

	task := models.Task{
		UserID:    user.ID,
		ProjectID: projectID,
		Title:     title,
		Status:    status,
		Priority:  priority,
	}
	if err := model.Create(ctx, &task); err != nil {
		return err
	}

	c.Successf("Created task #%d: %s [%s / %s]", task.ID, task.Title, task.Status, task.Priority)
	return nil
}
