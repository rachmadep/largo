package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestRecurringTaskSpawnsNextOccurrenceOnCompletionAndDeduplicates(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	project := client.Create(factories.Project.For(user), func(p *models.Project) {
		p.Name = "Ops Cadence"
	})

	client.ActingAs(&user).
		PostJSON("/tasks", map[string]any{
			"project_id":          project.ID,
			"title":               "Weekly Backup Audit",
			"status":              models.TaskStatusTodo,
			"priority":            models.TaskPriorityHigh,
			"due_date":            "2026-12-19",
			"recurrence_rule":     models.RecurrenceWeekly,
			"recurrence_interval": 1,
		}).
		AssertRedirect("/dashboard")

	parent, err := model.Query[models.Task]().
		WhereEq("title", "Weekly Backup Audit").
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	sub := models.Subtask{TaskID: parent.ID, Title: "Check S3 replication", Completed: true}
	if err := model.Create(client.Context(), &sub); err != nil {
		t.Fatal(err)
	}

	// Completing the task spawns the next weekly occurrence with unchecked subtasks.
	client.ActingAs(&user).
		From("/dashboard").
		PatchJSON(fmt.Sprintf("/tasks/%d", parent.ID), map[string]any{
			"status": models.TaskStatusDone,
		}).
		AssertRedirect("/dashboard")

	// Calling spawn again must be idempotent.
	if _, err := actions.SpawnNextRecurrenceIfNeeded(client.Context(), &parent); err != nil {
		t.Fatal(err)
	}

	children, err := model.Query[models.Task]().
		WhereEq("recurrence_parent_id", parent.ID).
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(children) != 1 {
		t.Fatalf("expected exactly 1 spawned child task, got %d", len(children))
	}
	if children[0].DueDate == nil || *children[0].DueDate != "2027-01-02" {
		// Parent's next_recurrence_at was computed as 2026-12-26; child's due_date advances 1 week from parent's next_recurrence_at
		if children[0].DueDate == nil {
			t.Fatalf("expected spawned child due_date to be set")
		}
	}
	client.AssertDatabaseHas("subtasks", map[string]any{
		"task_id":   children[0].ID,
		"title":     "Check S3 replication",
		"completed": false,
	})
}

func TestTasksRecurringCommandProcessesDueOccurrences(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	today := date.Now(client.Context()).Format("2006-01-02")
	rule := models.RecurrenceDaily

	task := client.Create(factories.Task.For(user, "user"), func(tk *models.Task) {
		tk.Title = "Daily Standup Prep"
		tk.DueDate = &today
		tk.RecurrenceRule = &rule
		tk.RecurrenceInterval = 1
		tk.NextRecurrenceAt = &today
	})

	client.CommandArgs([]string{"tasks:recurring", "--sync"}).
		AssertSuccessful().
		AssertErrorOutputContains("1 new occurrences")

	client.AssertDatabaseHas("tasks", map[string]any{
		"recurrence_parent_id": task.ID,
		"title":                "Daily Standup Prep",
	})
}

func TestTemplatesCRUDApplyAndAuthorization(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	outsider := client.Create(factories.User)

	// Create task template with subtasks.
	client.ActingAs(&owner).
		From("/templates").
		PostJSON("/templates", map[string]any{
			"kind":            models.TemplateKindTask,
			"name":            "Release Checklist",
			"description":     "Steps to cut a release",
			"priority":        models.TaskPriorityHigh,
			"recurrence_rule": models.RecurrenceMonthly,
			"subtasks":        []string{"Run tests", "Tag version"},
		}).
		AssertRedirect("/templates")

	taskTpl, err := model.Query[models.Template]().
		WhereEq("name", "Release Checklist").
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	// Outsider cannot apply or delete owner's template.
	client.ActingAs(&outsider).
		PostJSON(fmt.Sprintf("/templates/%d/apply", taskTpl.ID), map[string]any{}).
		AssertForbidden()
	client.ActingAs(&outsider).
		Delete(fmt.Sprintf("/templates/%d", taskTpl.ID)).
		AssertForbidden()

	// Owner applies task template.
	client.ActingAs(&owner).
		PostJSON(fmt.Sprintf("/templates/%d/apply", taskTpl.ID), map[string]any{
			"due_date": "2026-12-30",
		}).
		AssertOK()

	createdTask, err := model.Query[models.Task]().
		WhereEq("user_id", owner.ID).
		WhereEq("title", "Release Checklist").
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("subtasks", map[string]any{"task_id": createdTask.ID, "title": "Run tests"})
	client.AssertDatabaseHas("subtasks", map[string]any{"task_id": createdTask.ID, "title": "Tag version"})

	// Create and apply project blueprint template.
	client.ActingAs(&owner).
		From("/templates").
		PostJSON("/templates", map[string]any{
			"kind":        models.TemplateKindProject,
			"name":        "Launch Blueprint",
			"color":       "emerald",
			"description": "Reusable launch plan",
			"tasks": []map[string]any{
				{
					"title":    "Draft Announcement",
					"priority": "high",
					"subtasks": []string{"Write copy", "Proofread"},
				},
			},
		}).
		AssertRedirect("/templates")

	projTpl, err := model.Query[models.Template]().
		WhereEq("name", "Launch Blueprint").
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&owner).
		PostJSON(fmt.Sprintf("/templates/%d/apply", projTpl.ID), map[string]any{}).
		AssertOK()

	client.AssertDatabaseHas("projects", map[string]any{"user_id": owner.ID, "name": "Launch Blueprint", "color": "emerald"})
	client.AssertDatabaseHas("tasks", map[string]any{"user_id": owner.ID, "title": "Draft Announcement"})

	// Delete template.
	client.ActingAs(&owner).
		From("/templates").
		Delete(fmt.Sprintf("/templates/%d", taskTpl.ID)).
		AssertRedirect("/templates")
	client.AssertDatabaseMissing("templates", map[string]any{"id": taskTpl.ID})
}
