package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/workflowtest"

	"app/database/factories"
	"app/handlers/apitokens"
	"app/models"
	"app/tests"
	"app/workflows"
)

func TestExportWorkspaceWorkflowGeneratesCSVAndAllowsDownload(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	user := client.Create(factories.User)
	other := client.Create(factories.User)

	project := client.Create(factories.Project.For(user), func(p *models.Project) {
		p.Name = "Release Q1"
	})
	client.Create(factories.Task.For(user, "user"), func(tk *models.Task) {
		tk.ProjectID = &project.ID
		tk.Title = "Prepare changelog notes"
		tk.Status = models.TaskStatusInProgress
		tk.Priority = models.TaskPriorityHigh
	})

	exp := models.WorkspaceExport{
		UserID:    user.ID,
		ProjectID: &project.ID,
		Format:    models.ExportFormatCSV,
		Status:    models.ExportStatusQueued,
	}
	if err := model.Create(client.Context(), &exp); err != nil {
		t.Fatal(err)
	}

	run := workflowtest.Start(client, workflows.ExportWorkspace{
		ExportID:  exp.ID,
		UserID:    user.ID,
		ProjectID: &project.ID,
		Format:    models.ExportFormatCSV,
	})
	run.AssertCompleted()
	run.AssertStepRan("gather workspace data")
	run.AssertStepRan("render and store file")
	run.AssertStepRan("finalize export and notify")

	reloaded, err := model.Find[models.WorkspaceExport](client.Context(), exp.ID)
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.Status != models.ExportStatusCompleted || reloaded.TaskCount != 1 || reloaded.FilePath == nil || reloaded.FileName == nil {
		t.Fatalf("unexpected export state: %+v", reloaded)
	}

	client.Disk("local").AssertExists(*reloaded.FilePath)

	client.AssertDatabaseHas("notifications", map[string]any{
		"user_id": user.ID,
		"kind":    models.NotificationKindExportReady,
	})

	// Owner can download completed export; other user is forbidden.
	client.ActingAs(&other).Get(fmt.Sprintf("/exports/%d", exp.ID)).AssertForbidden()

	client.ActingAs(&user).
		Get(fmt.Sprintf("/exports/%d", exp.ID)).
		AssertOK().
		AssertDownload(*reloaded.FileName).
		AssertSee("Prepare changelog notes")
}

func TestSprintRolloverWorkflowReschedulesOverdueTasks(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	project := client.Create(factories.Project.For(owner), func(p *models.Project) {
		p.Name = "Sprint 14"
	})

	yesterday := client.Now().AddDate(0, 0, -1).Format("2006-01-02")
	expectedNewDue := client.Now().AddDate(0, 0, 7).Format("2006-01-02")

	overdueTask := client.Create(factories.Task.For(owner, "user"), func(tk *models.Task) {
		tk.ProjectID = &project.ID
		tk.Title = "Carry over migration check"
		tk.Status = models.TaskStatusTodo
		tk.DueDate = &yesterday
	})
	doneTask := client.Create(factories.Task.For(owner, "user"), func(tk *models.Task) {
		tk.ProjectID = &project.ID
		tk.Title = "Already shipped"
		tk.Status = models.TaskStatusDone
		tk.DueDate = &yesterday
	})

	run := workflowtest.Start(client, workflows.SprintRollover{
		ProjectID: project.ID,
		UserID:    owner.ID,
		ShiftDays: 7,
	})
	run.AssertCompletedWith(workflows.RolloverResult{
		ProjectName:  "Sprint 14",
		UpdatedCount: 1,
		NewDueDate:   expectedNewDue,
	})

	reloadedOverdue, err := model.Find[models.Task](client.Context(), overdueTask.ID)
	if err != nil {
		t.Fatal(err)
	}
	if reloadedOverdue.DueDate == nil || *reloadedOverdue.DueDate != expectedNewDue {
		t.Fatalf("expected overdue task due_date %s, got %v", expectedNewDue, reloadedOverdue.DueDate)
	}

	reloadedDone, err := model.Find[models.Task](client.Context(), doneTask.ID)
	if err != nil {
		t.Fatal(err)
	}
	if reloadedDone.DueDate == nil || *reloadedDone.DueDate != yesterday {
		t.Fatalf("expected done task due_date unchanged %s, got %v", yesterday, reloadedDone.DueDate)
	}
}

func TestAutomationsEndpointsAndAPIExportsStartWorkflows(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	project := client.Create(factories.Project.For(user), func(p *models.Project) {
		p.Name = "Workflow Ops"
	})

	started := workflowtest.New(client)

	client.ActingAs(&user).
		Get("/automations").
		AssertOK().
		AssertInertia("Automations/Index").
		AssertPropCount("projects", 1)

	client.ActingAs(&user).
		From("/automations").
		PostJSON("/exports", map[string]any{
			"format":     models.ExportFormatJSON,
			"project_id": project.ID,
		}).
		AssertRedirect("/automations")

	started.AssertStarted(func(w workflows.ExportWorkspace) bool {
		return w.UserID == user.ID && w.Format == models.ExportFormatJSON
	})

	client.ActingAs(&user).
		From("/automations").
		PostJSON(fmt.Sprintf("/projects/%d/rollover", project.ID), map[string]any{
			"shift_days": 7,
		}).
		AssertRedirect("/automations")

	started.AssertStarted(func(w workflows.SprintRollover) bool {
		return w.ProjectID == project.ID && w.ShiftDays == 7
	})

	// API v1 /exports enforces "exports" ability.
	readPlain := "lrg_read_only_no_exports_123456"
	readTok := models.APIToken{
		UserID:      user.ID,
		Name:        "Read Only",
		TokenHash:   apitokens.HashToken(readPlain),
		TokenPrefix: readPlain[:12],
		Abilities:   `["read"]`,
	}
	if err := model.Create(client.Context(), &readTok); err != nil {
		t.Fatal(err)
	}

	client.WithToken(readPlain).
		PostJSON("/api/v1/exports", map[string]any{"format": "csv"}).
		AssertForbidden()

	exportPlain := "lrg_export_scope_token_1234567"
	exportTok := models.APIToken{
		UserID:      user.ID,
		Name:        "Exporter",
		TokenHash:   apitokens.HashToken(exportPlain),
		TokenPrefix: exportPlain[:12],
		Abilities:   `["exports"]`,
	}
	if err := model.Create(client.Context(), &exportTok); err != nil {
		t.Fatal(err)
	}

	client.WithToken(exportPlain).
		PostJSON("/api/v1/exports", map[string]any{"format": "csv"}).
		AssertAccepted().
		AssertJSONPath("format", "csv")
}
