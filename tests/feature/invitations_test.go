package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/mails"
	"app/models"
	"app/tests"
)

func TestProjectOwnerCanSendAndRevokePendingInvitationLink(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	owner := client.Create(factories.User)
	outsider := client.Create(factories.User)

	project := client.Create(factories.Project.For(owner), func(p *models.Project) {
		p.Name = "Pending Invite Board"
		p.Color = "emerald"
	})

	client.ActingAs(&owner).
		From("/projects").
		Post(fmt.Sprintf("/projects/%d/members", project.ID), url.Values{
			"email": {"new.teammate@example.com"},
			"role":  {models.ProjectRoleAdmin},
		}).
		AssertRedirect("/projects")

	sent := emails.Queued[mails.ProjectInvitation]()
	if len(sent) != 1 {
		t.Fatalf("expected 1 queued project invitation email, got %d", len(sent))
	}

	link, err := url.Parse(sent[0].Mailable.AcceptURL)
	if err != nil {
		t.Fatal(err)
	}
	token := strings.TrimPrefix(link.Path, "/invitations/")

	// Public preview page renders invitation details.
	client.Get(link.RequestURI()).
		AssertOK().
		AssertInertia("Invitations/Show").
		AssertProp("invitation.valid", true).
		AssertProp("invitation.project_name", "Pending Invite Board").
		AssertProp("invitation.role", models.ProjectRoleAdmin)

	// Non-manager cannot revoke invitation.
	inv, err := model.Query[models.ProjectInvitation]().
		WhereEq("project_id", project.ID).
		WhereEq("email", "new.teammate@example.com").
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&outsider).
		Delete(fmt.Sprintf("/projects/%d/invitations/%d", project.ID, inv.ID)).
		AssertForbidden()

	// Registered account accepts via link and becomes project member.
	invitedUser := client.Create(factories.User, func(u *models.User) {
		u.Email = "new.teammate@example.com"
	})

	client.ActingAs(&invitedUser).
		Post(fmt.Sprintf("/invitations/%s/accept", token), nil).
		AssertRedirect(fmt.Sprintf("/dashboard?project_id=%d", project.ID))

	client.AssertDatabaseHas("project_members", map[string]any{
		"project_id": project.ID,
		"user_id":    invitedUser.ID,
		"role":       models.ProjectRoleAdmin,
	})
}

func TestSigningUpWithInvitedEmailAutoJoinsSharedProject(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	owner := client.Create(factories.User)

	project := client.Create(factories.Project.For(owner), func(p *models.Project) {
		p.Name = "Auto Join Launch"
	})

	client.ActingAs(&owner).
		From("/projects").
		Post(fmt.Sprintf("/projects/%d/members", project.ID), url.Values{
			"email": {"invited.signup@example.com"},
			"role":  {models.ProjectRoleMember},
		}).
		AssertRedirect("/projects")

	emails.AssertQueuedTimes[mails.ProjectInvitation](1)

	client.From("/register").
		Post("/register", url.Values{
			"name":                  {"Invited Signup"},
			"email":                 {"invited.signup@example.com"},
			"password":              {"secret123"},
			"password_confirmation": {"secret123"},
		}).
		AssertRedirect("/dashboard")

	createdUser, err := model.Query[models.User]().WhereEq("email", "invited.signup@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseHas("project_members", map[string]any{
		"project_id": project.ID,
		"user_id":    createdUser.ID,
		"role":       models.ProjectRoleMember,
	})
}
