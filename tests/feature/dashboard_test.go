package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestDashboardShowsOnlyCurrentUsersTasksAndStats(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	otherUser := client.Create(factories.User)

	client.Create(factories.Task.For(user, "user"), func(task *models.Task) {
		task.Title = "Build auth flow"
		task.Status = models.TaskStatusDone
		task.Priority = models.TaskPriorityHigh
	})
	client.Create(factories.Task.For(user, "user"), func(task *models.Task) {
		task.Title = "Wire Postgres"
		task.Status = models.TaskStatusInProgress
		task.Priority = models.TaskPriorityHigh
	})
	client.Create(factories.Task.For(otherUser, "user"), func(task *models.Task) {
		task.Title = "Secret other user task"
		task.Status = models.TaskStatusTodo
	})

	client.ActingAs(&user).
		Get("/dashboard").
		AssertOK().
		AssertInertia("Dashboard/Index").
		AssertPropCount("tasks", 2).
		AssertProp("stats.total", 2).
		AssertProp("stats.done", 1).
		AssertProp("stats.in_progress", 1).
		AssertProp("stats.high_priority", 1)
}

func TestDashboardFiltersTasksWhileKeepingOverallStats(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Create(factories.Task.For(user, "user"), func(task *models.Task) {
		task.Title = "Deploy PostgreSQL cluster"
		task.Status = models.TaskStatusTodo
		task.Priority = models.TaskPriorityHigh
	})
	client.Create(factories.Task.For(user, "user"), func(task *models.Task) {
		task.Title = "Write unit tests"
		task.Status = models.TaskStatusDone
		task.Priority = models.TaskPriorityLow
	})

	client.ActingAs(&user).
		Get("/dashboard?status=todo&search=postgres").
		AssertOK().
		AssertInertia("Dashboard/Index").
		AssertPropCount("tasks", 1).
		AssertProp("tasks.0.title", "Deploy PostgreSQL cluster").
		AssertProp("stats.total", 2)
}

func TestUsersCanCreateUpdateAndDeleteTheirOwnTasks(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).
		Post("/tasks", url.Values{
			"title":       {"Launch Laravel Go app"},
			"description": {"Verify tests and build binary"},
			"status":      {models.TaskStatusTodo},
			"priority":    {models.TaskPriorityHigh},
			"due_date":    {"2026-12-31"},
		}).
		AssertRedirect("/dashboard")

	client.AssertDatabaseHas("tasks", db.Values{
		"user_id":  user.ID,
		"title":    "Launch Laravel Go app",
		"status":   models.TaskStatusTodo,
		"priority": models.TaskPriorityHigh,
	})

	task := client.Create(factories.Task.For(user, "user"), func(task *models.Task) {
		task.Title = "Initial title"
		task.Status = models.TaskStatusTodo
	})

	client.ActingAs(&user).
		From("/dashboard").
		PatchJSON(client.Route("tasks.update", &task), map[string]any{
			"status": models.TaskStatusDone,
			"title":  "Updated title",
		}).
		AssertRedirect("/dashboard")

	client.AssertDatabaseHas("tasks", db.Values{
		"id":     task.ID,
		"title":  "Updated title",
		"status": models.TaskStatusDone,
	})

	client.ActingAs(&user).
		From("/dashboard").
		Delete(client.Route("tasks.destroy", &task)).
		AssertRedirect("/dashboard")

	client.AssertDatabaseMissing("tasks", db.Values{
		"id": task.ID,
	})
}

func TestUsersCannotModifyOrDeleteAnotherUsersTask(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	intruder := client.Create(factories.User)

	task := client.Create(factories.Task.For(owner, "user"), func(task *models.Task) {
		task.Title = "Owner task"
		task.Status = models.TaskStatusTodo
	})

	client.ActingAs(&intruder).
		PatchJSON(client.Route("tasks.update", &task), map[string]any{
			"status": models.TaskStatusDone,
		}).
		AssertForbidden()

	client.ActingAs(&intruder).
		Delete(client.Route("tasks.destroy", &task)).
		AssertForbidden()

	client.AssertDatabaseHas("tasks", db.Values{
		"id":     task.ID,
		"title":  "Owner task",
		"status": models.TaskStatusTodo,
	})
}

func TestDashboardFiltersTasksByProjectAndEagerLoadsProject(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	project := client.Create(factories.Project.For(user), func(p *models.Project) {
		p.Name = "Kanban Feature"
		p.Color = "indigo"
	})

	client.Create(factories.Task.For(user, "user").For(project), func(tk *models.Task) {
		tk.Title = "Build board UI"
		tk.Status = models.TaskStatusInProgress
	})
	client.Create(factories.Task.For(user, "user"), func(tk *models.Task) {
		tk.Title = "Uncategorized note"
		tk.Status = models.TaskStatusTodo
	})

	client.ActingAs(&user).
		Get(fmt.Sprintf("/dashboard?project_id=%d", project.ID)).
		AssertOK().
		AssertInertia("Dashboard/Index").
		AssertPropCount("tasks", 1).
		AssertProp("tasks.0.title", "Build board UI").
		AssertProp("tasks.0.project.name", "Kanban Feature").
		AssertProp("stats.total", 1)

	client.ActingAs(&user).
		Get("/dashboard?project_id=none").
		AssertOK().
		AssertInertia("Dashboard/Index").
		AssertPropCount("tasks", 1).
		AssertProp("tasks.0.title", "Uncategorized note").
		AssertProp("stats.total", 1)
}

func TestTasksRejectAnotherUsersProjectID(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)

	otherProject := client.Create(factories.Project.For(other), func(p *models.Project) {
		p.Name = "Other Users Project"
	})
	task := client.Create(factories.Task.For(user, "user"), func(tk *models.Task) {
		tk.Title = "My task"
	})

	client.ActingAs(&user).
		From("/dashboard").
		Post("/tasks", url.Values{
			"title":      {"Cross tenant task"},
			"project_id": {fmt.Sprintf("%d", otherProject.ID)},
		}).
		AssertRedirectBackWithErrors("project_id")

	client.ActingAs(&user).
		PatchJSON(client.Route("tasks.update", &task), map[string]any{
			"project_id": otherProject.ID,
		}).
		AssertUnprocessable()
}
