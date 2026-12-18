package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/broadcasttest"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/events"
	"app/models"
	"app/tests"
)

func TestUsersCanManageTaskSubtasks(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)
	task := client.Create(factories.Task.For(user, "user"))
	otherTask := client.Create(factories.Task.For(user, "user"))
	broadcasts := broadcasttest.New(client)

	client.ActingAs(&user).
		From("/dashboard").
		Post(fmt.Sprintf("/tasks/%d/subtasks", task.ID), url.Values{
			"title": {"Write nested handler tests"},
		}).
		AssertRedirect("/dashboard")

	client.AssertDatabaseHas("subtasks", db.Values{
		"task_id":   task.ID,
		"title":     "Write nested handler tests",
		"completed": false,
	})

	broadcasts.AssertBroadcasted(func(e events.WorkspaceUpdated, _ broadcasttest.Broadcast) bool {
		return e.Entity == "subtask" && e.Action == "created"
	})

	subtask, err := model.Query[models.Subtask]().WhereEq("task_id", task.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	// Nested route mismatch returns 404.
	client.ActingAs(&user).
		PatchJSON(fmt.Sprintf("/tasks/%d/subtasks/%d", otherTask.ID, subtask.ID), map[string]any{
			"completed": true,
		}).
		AssertNotFound()

	// Cross-user update is forbidden.
	client.ActingAs(&other).
		PatchJSON(fmt.Sprintf("/tasks/%d/subtasks/%d", task.ID, subtask.ID), map[string]any{
			"completed": true,
		}).
		AssertForbidden()

	// Owner can toggle completed and delete.
	client.ActingAs(&user).
		From("/dashboard").
		PatchJSON(fmt.Sprintf("/tasks/%d/subtasks/%d", task.ID, subtask.ID), map[string]any{
			"completed": true,
		}).
		AssertRedirect("/dashboard")

	client.AssertDatabaseHas("subtasks", db.Values{
		"id":        subtask.ID,
		"completed": true,
	})

	client.ActingAs(&user).
		From("/dashboard").
		Delete(fmt.Sprintf("/tasks/%d/subtasks/%d", task.ID, subtask.ID)).
		AssertRedirect("/dashboard")

	client.AssertDatabaseMissing("subtasks", db.Values{"id": subtask.ID})
}

func TestUsersCanAddAndDeleteTaskComments(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) {
		u.Name = "Rina Sari"
	})
	other := client.Create(factories.User)
	task := client.Create(factories.Task.For(user, "user"))

	client.ActingAs(&user).
		From("/dashboard").
		Post(fmt.Sprintf("/tasks/%d/comments", task.ID), url.Values{
			"body": {"Ready for QA review."},
		}).
		AssertRedirect("/dashboard")

	client.ActingAs(&user).
		Get("/dashboard").
		AssertOK().
		AssertInertia("Dashboard/Index").
		AssertProp("tasks.0.comments.0.body", "Ready for QA review.").
		AssertProp("tasks.0.comments.0.user.name", "Rina Sari")

	comment, err := model.Query[models.Comment]().WhereEq("task_id", task.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&other).
		Delete(fmt.Sprintf("/tasks/%d/comments/%d", task.ID, comment.ID)).
		AssertForbidden()

	client.ActingAs(&user).
		From("/dashboard").
		Delete(fmt.Sprintf("/tasks/%d/comments/%d", task.ID, comment.ID)).
		AssertRedirect("/dashboard")

	client.AssertDatabaseMissing("comments", db.Values{"id": comment.ID})
}

func TestUsersCanUploadDownloadAndDeleteTaskAttachments(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	user := client.Create(factories.User)
	other := client.Create(factories.User)
	task := client.Create(factories.Task.For(user, "user"))

	payload := []byte("sprint checklist\n- test upload\n")

	client.ActingAs(&user).
		From("/dashboard").
		Upload(fmt.Sprintf("/tasks/%d/attachments", task.ID), nil, webtest.File{
			Field:   "file",
			Name:    "notes.txt",
			Content: payload,
		}).
		AssertRedirect("/dashboard")

	att, err := model.Query[models.Attachment]().WhereEq("task_id", task.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if att.Name != "notes.txt" || att.Size != int64(len(payload)) {
		t.Fatalf("unexpected attachment metadata: %+v", att)
	}

	client.Disk("local").AssertExists(att.Path)

	// Other user cannot download or delete the attachment.
	client.ActingAs(&other).
		Get(fmt.Sprintf("/tasks/%d/attachments/%d", task.ID, att.ID)).
		AssertForbidden()

	client.ActingAs(&other).
		Delete(fmt.Sprintf("/tasks/%d/attachments/%d", task.ID, att.ID)).
		AssertForbidden()

	// Owner can download with original filename and content.
	client.ActingAs(&user).
		Get(fmt.Sprintf("/tasks/%d/attachments/%d", task.ID, att.ID)).
		AssertOK().
		AssertDownload("notes.txt").
		AssertSee("sprint checklist")

	// Deleting attachment removes both DB record and stored file.
	client.ActingAs(&user).
		From("/dashboard").
		Delete(fmt.Sprintf("/tasks/%d/attachments/%d", task.ID, att.ID)).
		AssertRedirect("/dashboard")

	client.AssertDatabaseMissing("attachments", db.Values{"id": att.ID})
	client.Disk("local").AssertMissing(att.Path)

	// Deleting parent task also cleans up any remaining attachment files.
	client.ActingAs(&user).
		From("/dashboard").
		Upload(fmt.Sprintf("/tasks/%d/attachments", task.ID), nil, webtest.File{
			Field:   "file",
			Name:    "spec.txt",
			Content: []byte("spec content"),
		}).
		AssertRedirect("/dashboard")

	remaining, err := model.Query[models.Attachment]().WhereEq("task_id", task.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.Disk("local").AssertExists(remaining.Path)

	client.ActingAs(&user).
		From("/dashboard").
		Delete(client.Route("tasks.destroy", &task)).
		AssertRedirect("/dashboard")

	client.AssertDatabaseMissing("attachments", db.Values{"id": remaining.ID})
	client.Disk("local").AssertMissing(remaining.Path)
}
