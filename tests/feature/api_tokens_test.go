package feature_test

import (
	"fmt"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/model"

	"app/database/factories"
	"app/handlers/apitokens"
	"app/models"
	"app/tests"
)

func TestAPIHealthReportsDatabaseAndCacheStatus(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/health").
		AssertOK().
		AssertJSON(map[string]any{
			"status":   "ok",
			"database": "ok",
			"cache":    "ok",
			"laravel":  laravel.Version,
		})
}

func TestOnlyVerifiedUsersCanCreatePersonalAccessTokens(t *testing.T) {
	client := tests.New(t)
	unverified := client.Create(factories.User.State(factories.Unverified))
	verified := client.Create(factories.User)

	client.ActingAs(&unverified).
		PostJSON("/settings/tokens", map[string]any{
			"name":            "Blocked Token",
			"abilities":       []string{"read"},
			"expires_in_days": 30,
		}).
		AssertForbidden()

	client.ActingAs(&verified).
		From("/settings").
		PostJSON("/settings/tokens", map[string]any{
			"name":            "CI Token",
			"abilities":       []string{"read", "write"},
			"expires_in_days": 30,
		}).
		AssertRedirect("/settings")

	client.AssertDatabaseHas("api_tokens", map[string]any{
		"user_id": verified.ID,
		"name":    "CI Token",
	})

	tok, err := model.Query[models.APIToken]().WhereEq("user_id", verified.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	// Revoking deletes the token.
	client.ActingAs(&verified).
		From("/settings").
		Delete(fmt.Sprintf("/settings/tokens/%d", tok.ID)).
		AssertRedirect("/settings")

	client.AssertDatabaseMissing("api_tokens", map[string]any{"id": tok.ID})
}

func TestVersionedAPISupportsBearerCRUDAbilityScopesAndExpiry(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	// Unauthenticated request gets 401.
	client.GetJSON("/api/v1/me").AssertUnauthorized()

	readOnlyPlain := "lrg_readonly_test_token_value_123456"
	readOnlyToken := models.APIToken{
		UserID:      user.ID,
		Name:        "Read Only",
		TokenHash:   apitokens.HashToken(readOnlyPlain),
		TokenPrefix: readOnlyPlain[:12],
		Abilities:   `["read"]`,
	}
	if err := model.Create(client.Context(), &readOnlyToken); err != nil {
		t.Fatal(err)
	}

	fullPlain := "lrg_fullaccess_test_token_value_123"
	exp := client.Now().Add(24 * time.Hour)
	fullToken := models.APIToken{
		UserID:      user.ID,
		Name:        "Full Access",
		TokenHash:   apitokens.HashToken(fullPlain),
		TokenPrefix: fullPlain[:12],
		Abilities:   `["read","write"]`,
		ExpiresAt:   &exp,
	}
	if err := model.Create(client.Context(), &fullToken); err != nil {
		t.Fatal(err)
	}

	// Read-only token can read /me, /projects, /tasks, /insights, but gets 403 on write.
	client.WithToken(readOnlyPlain).
		GetJSON("/api/v1/me").
		AssertOK().
		AssertJSONPath("email", user.Email)

	client.WithToken(readOnlyPlain).
		PostJSON("/api/v1/projects", map[string]any{
			"name":  "Blocked Project",
			"color": "indigo",
		}).
		AssertForbidden()

	// Write-capable token can create, update, list, and delete projects & tasks.
	type projectResp struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
	}
	createdProj := client.WithToken(fullPlain).
		PostJSON("/api/v1/projects", map[string]any{
			"name":  "API Automation",
			"color": "emerald",
		}).
		AssertCreated().
		JSON[projectResp]()

	type taskResp struct {
		ID     int64  `json:"id"`
		Title  string `json:"title"`
		Status string `json:"status"`
	}
	createdTask := client.WithToken(fullPlain).
		PostJSON("/api/v1/tasks", map[string]any{
			"project_id": createdProj.ID,
			"title":      "Sync webhooks",
			"status":     models.TaskStatusTodo,
			"priority":   models.TaskPriorityHigh,
		}).
		AssertCreated().
		JSON[taskResp]()

	client.WithToken(fullPlain).
		PatchJSON(fmt.Sprintf("/api/v1/tasks/%d", createdTask.ID), map[string]any{
			"status": models.TaskStatusDone,
		}).
		AssertOK().
		AssertJSONPath("status", models.TaskStatusDone)

	client.WithToken(fullPlain).
		GetJSON("/api/v1/tasks?status=done").
		AssertOK().
		AssertJSONPath("total", 1)

	client.WithToken(fullPlain).
		GetJSON("/api/v1/insights").
		AssertOK().
		AssertJSONPath("summary.completed_tasks", 1)

	client.WithToken(fullPlain).
		DeleteJSON(fmt.Sprintf("/api/v1/tasks/%d", createdTask.ID)).
		AssertNoContent()

	client.WithToken(fullPlain).
		DeleteJSON(fmt.Sprintf("/api/v1/projects/%d", createdProj.ID)).
		AssertNoContent()

	// Expired token is rejected with 401.
	client.Travel(25 * time.Hour)
	client.WithToken(fullPlain).GetJSON("/api/v1/me").AssertUnauthorized()
}
