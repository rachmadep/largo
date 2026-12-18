package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/broadcast"
	"go.laravel.com/broadcasttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/events"
	"app/models"
	"app/tests"
)

func TestProjectOwnerCanInviteUpdateAndRemoveMembers(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	teammate := client.Create(factories.User)
	outsider := client.Create(factories.User)

	project := client.Create(factories.Project.For(owner), func(p *models.Project) {
		p.Name = "Shared Roadmap"
		p.Color = "indigo"
	})

	// Non-member cannot invite collaborators.
	client.ActingAs(&outsider).
		Post(fmt.Sprintf("/projects/%d/members", project.ID), url.Values{
			"email": {teammate.Email},
			"role":  {models.ProjectRoleMember},
		}).
		AssertForbidden()

	// Owner invites teammate by email.
	client.ActingAs(&owner).
		From("/projects").
		Post(fmt.Sprintf("/projects/%d/members", project.ID), url.Values{
			"email": {teammate.Email},
			"role":  {models.ProjectRoleMember},
		}).
		AssertRedirect("/projects")

	membership, err := model.Query[models.ProjectMember]().
		WhereEq("project_id", project.ID).
		WhereEq("user_id", teammate.ID).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if membership.Role != models.ProjectRoleMember {
		t.Fatalf("expected member role, got %q", membership.Role)
	}

	client.AssertDatabaseHas("notifications", map[string]any{
		"user_id": teammate.ID,
		"kind":    models.NotificationKindProjectInvited,
	})

	// Owner promotes teammate to admin.
	client.ActingAs(&owner).
		From("/projects").
		Patch(fmt.Sprintf("/projects/%d/members/%d", project.ID, membership.ID), url.Values{
			"role": {models.ProjectRoleAdmin},
		}).
		AssertRedirect("/projects")

	updated, err := model.Find[models.ProjectMember](client.Context(), membership.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Role != models.ProjectRoleAdmin {
		t.Fatalf("expected admin role, got %q", updated.Role)
	}

	// Removing a member unassigns their tasks in that project.
	assignedTask := client.Create(factories.Task.For(owner, "user"), func(tk *models.Task) {
		tk.ProjectID = &project.ID
		tk.AssigneeID = &teammate.ID
		tk.Title = "Owned by removed member"
	})

	client.ActingAs(&owner).
		From("/projects").
		Delete(fmt.Sprintf("/projects/%d/members/%d", project.ID, membership.ID)).
		AssertRedirect("/projects")

	client.AssertDatabaseMissing("project_members", map[string]any{"id": membership.ID})

	reloadedTask, err := model.Find[models.Task](client.Context(), assignedTask.ID)
	if err != nil {
		t.Fatal(err)
	}
	if reloadedTask.AssigneeID != nil {
		t.Fatalf("expected assignee_id to be cleared when member removed, got %v", *reloadedTask.AssigneeID)
	}
}

func TestSharedProjectMembersCanCollaborateAndAssignTasks(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	member := client.Create(factories.User)

	project := client.Create(factories.Project.For(owner), func(p *models.Project) {
		p.Name = "Realtime Collaboration"
		p.Color = "sky"
	})

	membership := models.ProjectMember{
		ProjectID: project.ID,
		UserID:    member.ID,
		Role:      models.ProjectRoleMember,
	}
	if err := model.Create(client.Context(), &membership); err != nil {
		t.Fatal(err)
	}

	task := client.Create(factories.Task.For(owner, "user"), func(tk *models.Task) {
		tk.ProjectID = &project.ID
		tk.Title = "Draft release announcement"
		tk.Status = models.TaskStatusTodo
		tk.Priority = models.TaskPriorityHigh
	})

	// Member sees the shared project on /projects and /dashboard.
	client.ActingAs(&member).
		Get("/projects").
		AssertOK().
		AssertInertia("Projects/Index").
		AssertPropCount("projects", 1)

	client.ActingAs(&member).
		Get("/dashboard").
		AssertOK().
		AssertInertia("Dashboard/Index").
		AssertPropCount("tasks", 1)

	broadcasts := broadcasttest.New(client)

	// Member updates shared task status & assigns it back to owner (syncing both users' workspace channels).
	client.ActingAs(&member).
		PatchJSON(client.Route("tasks.update", &task), map[string]any{
			"status":      models.TaskStatusInProgress,
			"assignee_id": owner.ID,
		}).
		AssertRedirect("/dashboard")

	reloaded, err := model.Find[models.Task](client.Context(), task.ID)
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.Status != models.TaskStatusInProgress || reloaded.AssigneeID == nil || *reloaded.AssigneeID != owner.ID {
		t.Fatalf("expected updated status & assignee, got %+v", reloaded)
	}

	client.AssertDatabaseHas("notifications", map[string]any{
		"user_id": owner.ID,
		"task_id": task.ID,
		"kind":    models.NotificationKindTaskAssigned,
	})

	ownerChannel := broadcast.Private(fmt.Sprintf("workspace.%d", owner.ID))
	broadcasts.AssertBroadcasted(func(e events.WorkspaceUpdated, b broadcasttest.Broadcast) bool {
		return len(b.Channels) == 1 && b.Channels[0] == ownerChannel && e.Entity == "task" && e.Action == "updated"
	})

	// Member can collaborate via comments and subtasks.
	client.ActingAs(&member).
		Post(fmt.Sprintf("/tasks/%d/comments", task.ID), url.Values{
			"body": {"Ready for final copy review."},
		}).
		AssertRedirect("/dashboard")

	client.ActingAs(&member).
		Post(fmt.Sprintf("/tasks/%d/subtasks", task.ID), url.Values{
			"title": {"Proofread changelog"},
		}).
		AssertRedirect("/dashboard")

	// Regular member cannot delete the shared task or the owner's project.
	client.ActingAs(&member).Delete(client.Route("tasks.destroy", &task)).AssertForbidden()
	client.ActingAs(&member).Delete(client.Route("projects.destroy", &project)).AssertForbidden()
}

func TestProjectPresenceChannelAuthorization(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"BROADCAST_CONNECTION": "reverb",
		"REVERB_APP_ID":        "test-app",
		"REVERB_APP_KEY":       "test-key",
		"REVERB_APP_SECRET":    "test-secret",
	}))

	owner := client.Create(factories.User)
	member := client.Create(factories.User)
	outsider := client.Create(factories.User)

	project := client.Create(factories.Project.For(owner), func(p *models.Project) {
		p.Name = "Presence Board"
	})

	membership := models.ProjectMember{
		ProjectID: project.ID,
		UserID:    member.ID,
		Role:      models.ProjectRoleMember,
	}
	if err := model.Create(client.Context(), &membership); err != nil {
		t.Fatal(err)
	}

	payload := url.Values{
		"channel_name": {fmt.Sprintf("presence-project.%d", project.ID)},
		"socket_id":    {"55555.66666"},
	}

	client.Post("/broadcasting/auth", payload).AssertForbidden()
	client.ActingAs(&outsider).Post("/broadcasting/auth", payload).AssertForbidden()

	client.ActingAs(&owner).Post("/broadcasting/auth", payload).AssertOK()
	client.ActingAs(&member).Post("/broadcasting/auth", payload).AssertOK()
}
