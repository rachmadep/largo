package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/broadcast"
	"go.laravel.com/broadcasttest"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/events"
	"app/models"
	"app/tests"
)

func TestTaskMutationsBroadcastWorkspaceUpdatedToPrivateChannel(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	broadcasts := broadcasttest.New(client)

	client.ActingAs(&user).
		Post("/tasks", url.Values{
			"title":    {"Realtime task"},
			"status":   {models.TaskStatusTodo},
			"priority": {models.TaskPriorityHigh},
		}).
		AssertRedirect("/dashboard")

	expectedChannel := broadcast.Private(fmt.Sprintf("workspace.%d", user.ID))

	broadcasts.AssertBroadcasted(func(e events.WorkspaceUpdated, b broadcasttest.Broadcast) bool {
		return len(b.Channels) == 1 &&
			b.Channels[0] == expectedChannel &&
			e.Entity == "task" &&
			e.Action == "created"
	})

	task := client.Create(factories.Task.For(user, "user"), func(tk *models.Task) {
		tk.Title = "Move me"
		tk.Status = models.TaskStatusTodo
	})

	client.ActingAs(&user).
		PatchJSON(client.Route("tasks.update", &task), map[string]any{
			"status": models.TaskStatusDone,
		}).
		AssertRedirect("/dashboard")

	broadcasts.AssertBroadcasted(func(e events.WorkspaceUpdated, b broadcasttest.Broadcast) bool {
		return len(b.Channels) == 1 &&
			b.Channels[0] == expectedChannel &&
			e.Entity == "task" &&
			e.Action == "updated"
	})

	client.ActingAs(&user).
		From("/dashboard").
		Delete(client.Route("tasks.destroy", &task)).
		AssertRedirect("/dashboard")

	broadcasts.AssertBroadcasted(func(e events.WorkspaceUpdated, b broadcasttest.Broadcast) bool {
		return len(b.Channels) == 1 &&
			b.Channels[0] == expectedChannel &&
			e.Entity == "task" &&
			e.Action == "deleted"
	})
}

func TestProjectMutationsBroadcastWorkspaceUpdatedToPrivateChannel(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	broadcasts := broadcasttest.New(client)
	expectedChannel := broadcast.Private(fmt.Sprintf("workspace.%d", user.ID))

	client.ActingAs(&user).
		Post("/projects", url.Values{
			"name":  {"Realtime Project"},
			"color": {"indigo"},
		}).
		AssertRedirect("/projects")

	broadcasts.AssertBroadcasted(func(e events.WorkspaceUpdated, b broadcasttest.Broadcast) bool {
		return len(b.Channels) == 1 &&
			b.Channels[0] == expectedChannel &&
			e.Entity == "project" &&
			e.Action == "created"
	})

	project := client.Create(factories.Project.For(user), func(p *models.Project) {
		p.Name = "Update Project"
	})

	client.ActingAs(&user).
		From("/projects").
		Patch(client.Route("projects.update", &project), url.Values{
			"name":  {"Renamed Project"},
			"color": {"emerald"},
		}).
		AssertRedirect("/projects")

	broadcasts.AssertBroadcasted(func(e events.WorkspaceUpdated, b broadcasttest.Broadcast) bool {
		return len(b.Channels) == 1 &&
			b.Channels[0] == expectedChannel &&
			e.Entity == "project" &&
			e.Action == "updated"
	})

	client.ActingAs(&user).
		From("/projects").
		Delete(client.Route("projects.destroy", &project)).
		AssertRedirect("/projects")

	broadcasts.AssertBroadcasted(func(e events.WorkspaceUpdated, b broadcasttest.Broadcast) bool {
		return len(b.Channels) == 1 &&
			b.Channels[0] == expectedChannel &&
			e.Entity == "project" &&
			e.Action == "deleted"
	})
}

func TestWorkspacePrivateChannelAuthorization(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"BROADCAST_CONNECTION": "reverb",
		"REVERB_APP_ID":        "test-app",
		"REVERB_APP_KEY":       "test-key",
		"REVERB_APP_SECRET":    "test-secret",
	}))

	owner := client.Create(factories.User)
	other := client.Create(factories.User)

	channelName := fmt.Sprintf("private-workspace.%d", owner.ID)
	payload := url.Values{
		"channel_name": {channelName},
		"socket_id":    {"12345.67890"},
	}

	// Guests are rejected.
	client.Post("/broadcasting/auth", payload).AssertForbidden()

	// Another authenticated user is rejected.
	client.ActingAs(&other).Post("/broadcasting/auth", payload).AssertForbidden()

	// The channel owner receives a signed auth response.
	client.ActingAs(&owner).Post("/broadcasting/auth", payload).AssertOK()
}
