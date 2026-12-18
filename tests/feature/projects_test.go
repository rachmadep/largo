package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestGuestsAreRedirectedFromProjects(t *testing.T) {
	client := tests.New(t)

	client.Get("/projects").AssertRedirect("/login")
}

func TestUsersSeeOnlyTheirProjectsWithTaskCounts(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)

	project := client.Create(factories.Project.For(user), func(p *models.Project) {
		p.Name = "Alpha Project"
		p.Color = "indigo"
	})
	client.Create(factories.Project.For(other), func(p *models.Project) {
		p.Name = "Secret Project"
	})

	client.CreateMany(2, factories.Task.For(user, "user").For(project))

	client.ActingAs(&user).
		Get("/projects").
		AssertOK().
		AssertInertia("Projects/Index").
		AssertPropCount("projects", 1).
		AssertProp("projects.0.name", "Alpha Project").
		AssertProp("projects.0.tasks_count", 2)
}

func TestUsersCanCreateUpdateAndDeleteProjects(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).
		Post("/projects", url.Values{
			"name":        {"Backend Core"},
			"description": {"Core API and Postgres"},
			"color":       {"emerald"},
		}).
		AssertRedirect("/projects")

	client.AssertDatabaseHas("projects", db.Values{
		"user_id": user.ID,
		"name":    "Backend Core",
		"color":   "emerald",
	})

	project, err := model.Query[models.Project]().
		WhereEq("user_id", user.ID).
		WhereEq("name", "Backend Core").
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	task := client.Create(factories.Task.For(user, "user").For(project), func(tk *models.Task) {
		tk.Title = "Keep me after project delete"
	})

	client.ActingAs(&user).
		From("/projects").
		Patch(client.Route("projects.update", &project), url.Values{
			"name":  {"Backend Core v2"},
			"color": {"rose"},
		}).
		AssertRedirect("/projects")

	client.AssertDatabaseHas("projects", db.Values{
		"id":    project.ID,
		"name":  "Backend Core v2",
		"color": "rose",
	})

	// Deleting a project keeps tasks in workspace as uncategorized (project_id = NULL).
	client.ActingAs(&user).
		From("/projects").
		Delete(client.Route("projects.destroy", &project)).
		AssertRedirect("/projects")

	client.AssertDatabaseMissing("projects", db.Values{"id": project.ID})
	client.AssertDatabaseHas("tasks", db.Values{
		"id":         task.ID,
		"project_id": nil,
	})
}

func TestProjectNameMustBeUniquePerUser(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)

	client.Create(factories.Project.For(user), func(p *models.Project) {
		p.Name = "Roadmap"
	})

	// Same user cannot create duplicate name.
	client.ActingAs(&user).
		From("/projects").
		Post("/projects", url.Values{
			"name":  {"Roadmap"},
			"color": {"indigo"},
		}).
		AssertRedirectBackWithErrors("name")

	// Another user CAN create a project with the same name.
	client.ActingAs(&other).
		Post("/projects", url.Values{
			"name":  {"Roadmap"},
			"color": {"sky"},
		}).
		AssertRedirect("/projects")
}

func TestUsersCannotUpdateOrDeleteAnotherUsersProject(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	intruder := client.Create(factories.User)

	project := client.Create(factories.Project.For(owner), func(p *models.Project) {
		p.Name = "Owner Project"
	})

	client.ActingAs(&intruder).
		Patch(client.Route("projects.update", &project), url.Values{
			"name":  {"Hacked"},
			"color": {"zinc"},
		}).
		AssertForbidden()

	client.ActingAs(&intruder).
		Delete(client.Route("projects.destroy", &project)).
		AssertForbidden()

	client.AssertDatabaseHas("projects", db.Values{
		"id":   project.ID,
		"name": "Owner Project",
	})
}
