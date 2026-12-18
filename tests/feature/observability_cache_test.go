package feature_test

import (
	"testing"

	"go.laravel.com/cache"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestInsightsAreCachedAndInvalidatedOnTaskMutation(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Create(factories.Task.For(user, "user"), func(tk *models.Task) {
		tk.Title = "Initial Cached Task"
		tk.Status = models.TaskStatusTodo
	})

	// Visiting /insights populates the cache.
	client.ActingAs(&user).
		Get("/insights").
		AssertOK().
		AssertInertia("Insights/Index").
		AssertProp("summary.total_tasks", 1)

	cached, ok, err := cache.Get[actions.InsightsPayload](client.Context(), actions.InsightsCacheKey(user.ID))
	if err != nil {
		t.Fatal(err)
	}
	if !ok || cached.Summary.TotalTasks != 1 {
		t.Fatalf("expected cached insights with 1 task, got ok=%v payload=%+v", ok, cached)
	}

	// Creating a new task dispatches ActivityRecorded which invalidates Insights cache.
	client.ActingAs(&user).
		From("/dashboard").
		PostJSON("/tasks", map[string]any{
			"title":    "Cache Busting Task",
			"status":   models.TaskStatusDone,
			"priority": models.TaskPriorityHigh,
		}).
		AssertRedirect("/dashboard")

	_, stillCached, err := cache.Get[actions.InsightsPayload](client.Context(), actions.InsightsCacheKey(user.ID))
	if err != nil {
		t.Fatal(err)
	}
	if stillCached {
		t.Fatal("expected insights cache key to be invalidated after task creation")
	}

	// Next /insights visit reflects the newly created task.
	client.ActingAs(&user).
		Get("/insights").
		AssertOK().
		AssertInertia("Insights/Index").
		AssertProp("summary.total_tasks", 2).
		AssertProp("summary.completed_tasks", 1)
}

func TestSecurityHeadersAreAppliedToResponses(t *testing.T) {
	client := tests.New(t)

	client.Get("/api/health").
		AssertOK().
		AssertHeader("Referrer-Policy", "strict-origin-when-cross-origin").
		AssertHeader("Permissions-Policy", "camera=(), microphone=(), geolocation=()").
		AssertHeader("X-Permitted-Cross-Domain-Policies", "none").
		AssertHeader("X-Frame-Options", "SAMEORIGIN").
		AssertHeader("X-Content-Type-Options", "nosniff")
}
