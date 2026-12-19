package feature_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTimeTrackingTimerStartStopAutoStopAndManualLogs(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	outsider := client.Create(factories.User)
	project := client.Create(factories.Project.For(owner), func(p *models.Project) {
		p.Name = "Billing Sprint"
	})

	taskA := client.Create(factories.Task.For(owner, "user"), func(tk *models.Task) {
		tk.ProjectID = &project.ID
		tk.Title = "API Profiling"
	})
	taskB := client.Create(factories.Task.For(owner, "user"), func(tk *models.Task) {
		tk.ProjectID = &project.ID
		tk.Title = "Cache Tuning"
	})

	client.Freeze()

	// Outsider cannot start a timer on owner's task.
	client.ActingAs(&outsider).
		PostJSON(fmt.Sprintf("/tasks/%d/timer/start", taskA.ID), map[string]any{}).
		AssertForbidden()

	// Start timer on Task A, advance 45 minutes, stop timer -> 2700s logged.
	client.ActingAs(&owner).
		From("/dashboard").
		PostJSON(fmt.Sprintf("/tasks/%d/timer/start", taskA.ID), map[string]any{}).
		AssertRedirect("/dashboard")

	client.Travel(45 * time.Minute)

	client.ActingAs(&owner).
		From("/dashboard").
		PostJSON(fmt.Sprintf("/tasks/%d/timer/stop", taskA.ID), map[string]any{}).
		AssertRedirect("/dashboard")

	client.AssertDatabaseHas("time_entries", map[string]any{
		"task_id":          taskA.ID,
		"user_id":          owner.ID,
		"duration_seconds": 2700,
	})

	// Starting a timer on Task A then Task B auto-stops Task A's running timer.
	client.ActingAs(&owner).
		From("/dashboard").
		PostJSON(fmt.Sprintf("/tasks/%d/timer/start", taskA.ID), map[string]any{}).
		AssertRedirect("/dashboard")
	client.Travel(10 * time.Minute)
	client.ActingAs(&owner).
		From("/dashboard").
		PostJSON(fmt.Sprintf("/tasks/%d/timer/start", taskB.ID), map[string]any{}).
		AssertRedirect("/dashboard")

	runningCount, err := model.Query[models.TimeEntry]().
		WhereEq("user_id", owner.ID).
		WhereNull("ended_at").
		Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if runningCount != 1 {
		t.Fatalf("expected exactly 1 running timer after auto-stop, got %d", runningCount)
	}

	// Manual work log & delete authorization.
	client.ActingAs(&owner).
		From("/dashboard").
		PostJSON(fmt.Sprintf("/tasks/%d/time-entries", taskA.ID), map[string]any{
			"duration_minutes": 30,
			"note":             "SQL trace review",
		}).
		AssertRedirect("/dashboard")

	entry, err := model.Query[models.TimeEntry]().
		WhereEq("task_id", taskA.ID).
		WhereEq("note", "SQL trace review").
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&outsider).
		Delete(fmt.Sprintf("/tasks/%d/time-entries/%d", taskA.ID, entry.ID)).
		AssertForbidden()

	// Insights TimeSummary aggregates completed entries (2700 + 600 + 1800 = 5100s).
	payload, err := actions.BuildInsights(client.Context(), owner.ID)
	if err != nil {
		t.Fatal(err)
	}
	if payload.TimeSummary.TotalSeconds != 5100 {
		t.Fatalf("expected total_seconds 5100, got %d", payload.TimeSummary.TotalSeconds)
	}
	if payload.TimeSummary.ActiveTimers != 1 {
		t.Fatalf("expected 1 active timer, got %d", payload.TimeSummary.ActiveTimers)
	}

	client.ActingAs(&owner).
		From("/dashboard").
		Delete(fmt.Sprintf("/tasks/%d/time-entries/%d", taskA.ID, entry.ID)).
		AssertRedirect("/dashboard")
	client.AssertDatabaseMissing("time_entries", map[string]any{"id": entry.ID})
}
