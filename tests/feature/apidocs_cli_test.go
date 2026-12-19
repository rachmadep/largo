package feature_test

import (
	"encoding/json"
	"strings"
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestOpenAPISpecAndScalarDocsArePubliclyServed(t *testing.T) {
	client := tests.New(t)

	specRes := client.Get("/api/openapi.json").AssertOK()
	if !strings.Contains(specRes.Header.Get("Content-Type"), "application/json") {
		t.Fatalf("expected application/json content-type, got %q", specRes.Header.Get("Content-Type"))
	}

	var spec map[string]any
	if err := json.Unmarshal([]byte(specRes.Body), &spec); err != nil {
		t.Fatalf("invalid OpenAPI JSON: %v", err)
	}
	if spec["openapi"] != "3.1.0" {
		t.Fatalf("expected openapi 3.1.0, got %v", spec["openapi"])
	}
	paths, ok := spec["paths"].(map[string]any)
	if !ok || paths["/v1/tasks"] == nil || paths["/v1/projects"] == nil {
		t.Fatalf("expected /v1/tasks and /v1/projects in OpenAPI spec paths")
	}

	docsRes := client.Get("/api/docs").AssertOK()
	body := docsRes.Body
	if !strings.Contains(body, "/api/openapi.json") || !strings.Contains(body, "@scalar/api-reference") {
		t.Fatalf("expected Scalar docs HTML referencing /api/openapi.json")
	}
}

func TestTasksCLICreatesAndListsTasks(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	project := client.Create(factories.Project.For(user), func(p *models.Project) {
		p.Name = "CLI Workspace"
	})

	client.CommandArgs([]string{
		"tasks:create",
		"--email", user.Email,
		"--title", "Automate Release Notes",
		"--priority", "high",
		"--status", "in_progress",
		"--project", project.Name,
	}).AssertSuccessful().AssertErrorOutputContains("Automate Release Notes")

	client.AssertDatabaseHas("tasks", map[string]any{
		"user_id":    user.ID,
		"project_id": project.ID,
		"title":      "Automate Release Notes",
		"priority":   models.TaskPriorityHigh,
		"status":     models.TaskStatusInProgress,
	})

	client.CommandArgs([]string{
		"tasks:list",
		"--email", user.Email,
		"--priority", "high",
		"--json",
	}).AssertSuccessful().AssertOutputContains(`"title": "Automate Release Notes"`)

	client.CommandArgs([]string{
		"tasks:list",
		"--email", "nobody@example.com",
	}).AssertFailed()
}
