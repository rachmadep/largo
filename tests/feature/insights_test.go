package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestGuestsAreRedirectedFromInsights(t *testing.T) {
	client := tests.New(t)

	client.Get("/insights").AssertRedirect("/login")
}

func TestDomainActionsRecordActivityLogsViaEventListener(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).
		Post("/projects", url.Values{
			"name":  {"Insights Project"},
			"color": {"indigo"},
		}).
		AssertRedirect("/projects")

	project, err := model.Query[models.Project]().WhereEq("user_id", user.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).
		Post("/tasks", url.Values{
			"title":      {"Build analytics chart"},
			"project_id": {fmt.Sprintf("%d", project.ID)},
			"status":     {models.TaskStatusTodo},
			"priority":   {models.TaskPriorityHigh},
		}).
		AssertRedirect("/dashboard")

	task, err := model.Query[models.Task]().WhereEq("user_id", user.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).
		PatchJSON(client.Route("tasks.update", &task), map[string]any{
			"status": models.TaskStatusDone,
		}).
		AssertRedirect("/dashboard")

	client.ActingAs(&user).
		From("/dashboard").
		Post(fmt.Sprintf("/tasks/%d/comments", task.ID), url.Values{
			"body": {"Chart verified in dark mode."},
		}).
		AssertRedirect("/dashboard")

	client.AssertDatabaseHas("activity_logs", map[string]any{
		"user_id":       user.ID,
		"action":        "project.created",
		"subject_title": "Insights Project",
	})
	client.AssertDatabaseHas("activity_logs", map[string]any{
		"user_id":       user.ID,
		"action":        "task.created",
		"subject_title": "Build analytics chart",
	})
	client.AssertDatabaseHas("activity_logs", map[string]any{
		"user_id": user.ID,
		"task_id": task.ID,
		"action":  "task.completed",
	})
	client.AssertDatabaseHas("activity_logs", map[string]any{
		"user_id": user.ID,
		"task_id": task.ID,
		"action":  "comment.created",
	})
}

func TestInsightsPageReturnsScopedMetricsWorkloadAndActivityFeed(t *testing.T) {
	client := tests.New(t)
	alice := client.Create(factories.User, func(u *models.User) { u.Name = "Alice Tan" })
	bob := client.Create(factories.User, func(u *models.User) { u.Name = "Bob Wijaya" })

	yesterday := client.Now().AddDate(0, 0, -1).Format("2006-01-02")

	project := client.Create(factories.Project.For(alice), func(p *models.Project) {
		p.Name = "Platform V2"
		p.Color = "emerald"
	})

	client.Create(factories.Task.For(alice, "user").For(project), func(tk *models.Task) {
		tk.Title = "Finish migrations"
		tk.Status = models.TaskStatusDone
		tk.Priority = models.TaskPriorityMedium
		tk.AssigneeID = &alice.ID
	})
	client.Create(factories.Task.For(alice, "user").For(project), func(tk *models.Task) {
		tk.Title = "Resolve overdue SSL alert"
		tk.Status = models.TaskStatusInProgress
		tk.Priority = models.TaskPriorityHigh
		tk.DueDate = &yesterday
		tk.AssigneeID = &alice.ID
	})

	// Bob's private data must not leak into Alice's Insights.
	client.Create(factories.Task.For(bob, "user"), func(tk *models.Task) {
		tk.Title = "Bob private task"
		tk.Status = models.TaskStatusTodo
	})
	bobLog := models.ActivityLog{
		UserID:       bob.ID,
		Action:       "task.created",
		SubjectType:  "task",
		SubjectTitle: "Bob secret log",
	}
	if err := model.Create(client.Context(), &bobLog); err != nil {
		t.Fatal(err)
	}

	aliceLog := models.ActivityLog{
		UserID:       alice.ID,
		ProjectID:    &project.ID,
		Action:       "task.completed",
		SubjectType:  "task",
		SubjectTitle: "Finish migrations",
	}
	if err := model.Create(client.Context(), &aliceLog); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&alice).
		Get("/insights").
		AssertOK().
		AssertInertia("Insights/Index").
		AssertProp("summary.total_tasks", 2).
		AssertProp("summary.completed_tasks", 1).
		AssertProp("summary.completion_rate", 50).
		AssertProp("summary.overdue_count", 1).
		AssertProp("summary.high_priority_open", 1).
		AssertPropCount("project_breakdown", 1).
		AssertProp("project_breakdown.0.name", "Platform V2").
		AssertPropCount("assignee_workload", 1).
		AssertProp("assignee_workload.0.name", "Alice Tan").
		AssertPropCount("daily_trend", 7).
		AssertPropCount("overdue_tasks", 1).
		AssertProp("overdue_tasks.0.title", "Resolve overdue SSL alert").
		AssertPropCount("activities", 1).
		AssertProp("activities.0.subject_title", "Finish migrations")
}
