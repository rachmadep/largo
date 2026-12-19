package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestMultiWorkspaceCreationMembersRBACAndSwitching(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	member := client.Create(factories.User)
	outsider := client.Create(factories.User)

	// Owner creates a workspace.
	client.ActingAs(&owner).
		From("/workspaces").
		PostJSON("/workspaces", map[string]any{
			"name":  "Platform Engineering",
			"color": "sky",
		}).
		AssertRedirect("/workspaces")

	ws, err := model.Query[models.Workspace]().
		WhereEq("name", "Platform Engineering").
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	// Outsider cannot switch to or manage owner's workspace.
	client.ActingAs(&outsider).
		PostJSON("/workspaces/switch", map[string]any{
			"workspace_id": ws.ID,
		}).
		AssertForbidden()
	client.ActingAs(&outsider).
		Delete(fmt.Sprintf("/workspaces/%d", ws.ID)).
		AssertForbidden()

	// Owner adds member to workspace.
	client.ActingAs(&owner).
		From("/workspaces").
		PostJSON(fmt.Sprintf("/workspaces/%d/members", ws.ID), map[string]any{
			"email": member.Email,
			"role":  models.WorkspaceRoleMember,
		}).
		AssertRedirect("/workspaces")

	// Owner switches into workspace and creates a project -> auto-scoped to workspace.
	client.ActingAs(&owner).
		From("/workspaces").
		PostJSON("/workspaces/switch", map[string]any{
			"workspace_id": ws.ID,
		}).
		AssertRedirect("/workspaces")

	refreshedOwner := client.Find[models.User](owner.ID)
	if refreshedOwner.CurrentWorkspaceID == nil || *refreshedOwner.CurrentWorkspaceID != ws.ID {
		t.Fatalf("expected current_workspace_id %d, got %v", ws.ID, refreshedOwner.CurrentWorkspaceID)
	}

	client.ActingAs(&refreshedOwner).
		From("/projects").
		PostJSON("/projects", map[string]any{
			"name":  "Core Infra",
			"color": "sky",
		}).
		AssertRedirect("/projects")

	client.AssertDatabaseHas("projects", map[string]any{
		"name":         "Core Infra",
		"workspace_id": ws.ID,
	})

	wsProject, err := model.Query[models.Project]().
		WhereEq("name", "Core Infra").
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	// Also create a personal (unscoped) project for owner.
	personalProj := client.Create(factories.Project.For(owner), func(p *models.Project) {
		p.Name = "Personal Notes"
		p.WorkspaceID = nil
	})

	// Member can access workspace project via workspace membership!
	canAccess, err := models.CanAccessProjectID(client.Context(), wsProject.ID, member.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !canAccess {
		t.Fatal("expected workspace member to access workspace project")
	}

	// Member cannot delete workspace.
	client.ActingAs(&member).
		Delete(fmt.Sprintf("/workspaces/%d", ws.ID)).
		AssertForbidden()

	// ScopedAccessibleProjectIDs returns only workspace project when switched in.
	scopedIDs, err := models.ScopedAccessibleProjectIDs(client.Context(), &refreshedOwner)
	if err != nil {
		t.Fatal(err)
	}
	if len(scopedIDs) != 1 || scopedIDs[0] != wsProject.ID {
		t.Fatalf("expected only workspace project %d when scoped, got %v", wsProject.ID, scopedIDs)
	}

	// Switching back to All Workspaces (nil) exposes both projects.
	client.ActingAs(&refreshedOwner).
		From("/workspaces").
		PostJSON("/workspaces/switch", map[string]any{
			"workspace_id": nil,
		}).
		AssertRedirect("/workspaces")

	allOwner := client.Find[models.User](owner.ID)
	allIDs, err := models.ScopedAccessibleProjectIDs(client.Context(), &allOwner)
	if err != nil {
		t.Fatal(err)
	}
	if len(allIDs) < 2 {
		t.Fatalf("expected at least 2 projects including %d, got %v", personalProj.ID, allIDs)
	}
}
