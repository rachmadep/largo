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

func TestProjectManagersCanCreateUpdateAndDeleteLabels(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	outsider := client.Create(factories.User)

	project := client.Create(factories.Project.For(owner), func(p *models.Project) {
		p.Name = "Labelled Roadmap"
	})

	client.ActingAs(&outsider).
		PostJSON(fmt.Sprintf("/projects/%d/labels", project.ID), map[string]any{
			"name":  "Blocked",
			"color": "rose",
		}).
		AssertForbidden()

	client.ActingAs(&owner).
		From("/projects").
		Post(fmt.Sprintf("/projects/%d/labels", project.ID), url.Values{
			"name":  {"Backend"},
			"color": {"indigo"},
		}).
		AssertRedirect("/projects")

	label, err := model.Query[models.Label]().
		WhereEq("project_id", project.ID).
		WhereEq("name", "Backend").
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&owner).
		From("/projects").
		PatchJSON(fmt.Sprintf("/projects/%d/labels/%d", project.ID, label.ID), map[string]any{
			"name":  "API",
			"color": "sky",
		}).
		AssertRedirect("/projects")

	client.AssertDatabaseHas("labels", map[string]any{
		"id":    label.ID,
		"name":  "API",
		"color": "sky",
	})

	client.ActingAs(&owner).
		From("/projects").
		Delete(fmt.Sprintf("/projects/%d/labels/%d", project.ID, label.ID)).
		AssertRedirect("/projects")

	client.AssertDatabaseMissing("labels", map[string]any{"id": label.ID})
}

func TestTasksSyncLabelsFilterDashboardAndRenderCalendarView(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	projA := client.Create(factories.Project.For(user), func(p *models.Project) { p.Name = "Proj A" })
	projB := client.Create(factories.Project.For(user), func(p *models.Project) { p.Name = "Proj B" })

	lblA := models.Label{ProjectID: projA.ID, Name: "Urgent", Color: "rose"}
	lblB := models.Label{ProjectID: projB.ID, Name: "Foreign", Color: "amber"}
	if err := model.Create(client.Context(), &lblA); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &lblB); err != nil {
		t.Fatal(err)
	}

	// Rejects label belonging to a different project.
	client.ActingAs(&user).
		PostJSON("/tasks", map[string]any{
			"project_id": projA.ID,
			"title":      "Bad Label Task",
			"status":     models.TaskStatusTodo,
			"priority":   models.TaskPriorityMedium,
			"label_ids":  []int64{lblB.ID},
		}).
		AssertUnprocessable().
		AssertInvalid("label_ids")

	// Attaches valid label.
	client.ActingAs(&user).
		From("/dashboard").
		PostJSON("/tasks", map[string]any{
			"project_id": projA.ID,
			"title":      "Labelled Feature",
			"status":     models.TaskStatusTodo,
			"priority":   models.TaskPriorityHigh,
			"label_ids":  []int64{lblA.ID},
		}).
		AssertRedirect("/dashboard")

	// Unlabelled task in same project.
	client.Create(factories.Task.For(user, "user"), func(tk *models.Task) {
		tk.ProjectID = &projA.ID
		tk.Title = "Unlabelled Task"
	})

	client.ActingAs(&user).
		Get(fmt.Sprintf("/dashboard?label_id=%d", lblA.ID)).
		AssertOK().
		AssertInertia("Dashboard/Index").
		AssertPropCount("tasks", 1).
		AssertProp("tasks.0.title", "Labelled Feature")

	client.ActingAs(&user).
		Get("/dashboard?view=calendar").
		AssertOK().
		AssertInertia("Dashboard/Index").
		AssertProp("filters.view", "calendar").
		AssertPropCount("tasks", 2)
}

func TestUsersCanPerformBulkTaskActionsWithAuthorization(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)

	t1 := client.Create(factories.Task.For(user, "user"), func(tk *models.Task) {
		tk.Status = models.TaskStatusTodo
		tk.Priority = models.TaskPriorityLow
	})
	t2 := client.Create(factories.Task.For(user, "user"), func(tk *models.Task) {
		tk.Status = models.TaskStatusTodo
		tk.Priority = models.TaskPriorityLow
	})
	otherTask := client.Create(factories.Task.For(other, "user"))

	// Cannot bulk update someone else's task.
	client.ActingAs(&user).
		PostJSON("/tasks/bulk", map[string]any{
			"task_ids": []int64{t1.ID, otherTask.ID},
			"action":   "status",
			"status":   models.TaskStatusDone,
		}).
		AssertForbidden()

	// Bulk status update.
	client.ActingAs(&user).
		From("/dashboard").
		PostJSON("/tasks/bulk", map[string]any{
			"task_ids": []int64{t1.ID, t2.ID},
			"action":   "status",
			"status":   models.TaskStatusDone,
		}).
		AssertRedirect("/dashboard")

	client.AssertDatabaseHas("tasks", map[string]any{"id": t1.ID, "status": models.TaskStatusDone})
	client.AssertDatabaseHas("tasks", map[string]any{"id": t2.ID, "status": models.TaskStatusDone})

	// Bulk priority update.
	client.ActingAs(&user).
		From("/dashboard").
		PostJSON("/tasks/bulk", map[string]any{
			"task_ids": []int64{t1.ID, t2.ID},
			"action":   "priority",
			"priority": models.TaskPriorityHigh,
		}).
		AssertRedirect("/dashboard")

	client.AssertDatabaseHas("tasks", map[string]any{"id": t1.ID, "priority": models.TaskPriorityHigh})

	// Bulk delete.
	client.ActingAs(&user).
		From("/dashboard").
		PostJSON("/tasks/bulk", map[string]any{
			"task_ids": []int64{t1.ID, t2.ID},
			"action":   "delete",
		}).
		AssertRedirect("/dashboard")

	client.AssertDatabaseMissing("tasks", map[string]any{"id": t1.ID})
	client.AssertDatabaseMissing("tasks", map[string]any{"id": t2.ID})
}
