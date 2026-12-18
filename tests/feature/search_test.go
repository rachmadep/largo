package feature_test

import (
	"encoding/json"
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestGuestsAreRedirectedFromSearch(t *testing.T) {
	client := tests.New(t)

	client.Get("/search").AssertRedirect("/login")
}

func TestSearchReturnsOnlyCurrentUsersMatchingProjectsAndTasks(t *testing.T) {
	client := tests.New(t)
	alice := client.Create(factories.User)
	bob := client.Create(factories.User)

	aliceProject := models.Project{
		UserID: alice.ID,
		Name:   "Reverb Sync Engine",
		Color:  "sky",
	}
	if err := model.Create(client.Context(), &aliceProject); err != nil {
		t.Fatal(err)
	}

	bobProject := models.Project{
		UserID: bob.ID,
		Name:   "Reverb Secret Plan",
		Color:  "rose",
	}
	if err := model.Create(client.Context(), &bobProject); err != nil {
		t.Fatal(err)
	}

	aliceTask := models.Task{
		UserID:    alice.ID,
		ProjectID: &aliceProject.ID,
		Title:     "Tune Reverb WebSocket heartbeat",
		Status:    models.TaskStatusInProgress,
		Priority:  models.TaskPriorityHigh,
	}
	if err := model.Create(client.Context(), &aliceTask); err != nil {
		t.Fatal(err)
	}

	otherAliceTask := models.Task{
		UserID:   alice.ID,
		Title:    "Write deployment checklist",
		Status:   models.TaskStatusTodo,
		Priority: models.TaskPriorityLow,
	}
	if err := model.Create(client.Context(), &otherAliceTask); err != nil {
		t.Fatal(err)
	}

	bobTask := models.Task{
		UserID:    bob.ID,
		ProjectID: &bobProject.ID,
		Title:     "Reverb secret token rotation",
		Status:    models.TaskStatusTodo,
		Priority:  models.TaskPriorityHigh,
	}
	if err := model.Create(client.Context(), &bobTask); err != nil {
		t.Fatal(err)
	}

	res := client.ActingAs(&alice).GetJSON("/search?q=reverb").AssertOK()

	var body struct {
		Projects []models.Project `json:"projects"`
		Tasks    []models.Task    `json:"tasks"`
	}
	if err := json.Unmarshal([]byte(res.Body), &body); err != nil {
		t.Fatal(err)
	}

	if len(body.Projects) != 1 || body.Projects[0].ID != aliceProject.ID {
		t.Fatalf("expected only Alice's Reverb project, got %+v", body.Projects)
	}

	if len(body.Tasks) != 1 || body.Tasks[0].ID != aliceTask.ID {
		t.Fatalf("expected only Alice's Reverb task, got %+v", body.Tasks)
	}
}
