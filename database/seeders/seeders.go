package seeders

import (
	"context"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database, WithoutEvents: true},
}

func database(ctx context.Context) error {
	demoUser, err := model.Query[models.User]().WhereEq("email", "demo@example.com").First(ctx)
	if err != nil {
		if !db.IsNotFound(err) {
			return err
		}

		hashed, hashErr := hash.Make(ctx, "password")
		if hashErr != nil {
			return hashErr
		}

		demoUser, err = factories.User.Create(ctx, func(user *models.User) {
			user.Name = "Demo User"
			user.Email = "demo@example.com"
			user.Password = hashed
		})
		if err != nil {
			return err
		}
	}

	text := func(s string) *string { return &s }

	projects, err := model.Query[models.Project]().WhereEq("user_id", demoUser.ID).OrderBy("id").Get(ctx)
	if err != nil {
		return err
	}

	if len(projects) == 0 {
		seedProjects := []models.Project{
			{
				UserID:      demoUser.ID,
				Name:        "Backend Core",
				Description: text("PostgreSQL migrations, session auth, policies, and Go handlers."),
				Color:       "indigo",
			},
			{
				UserID:      demoUser.ID,
				Name:        "Svelte UI",
				Description: text("Inertia v3 + Svelte 5 pages, Kanban board interactions, and Tailwind v4."),
				Color:       "rose",
			},
			{
				UserID:      demoUser.ID,
				Name:        "DevOps & Launch",
				Description: text("Automated tests, Docker setup, and production binary builds."),
				Color:       "emerald",
			},
		}

		for i := range seedProjects {
			if err := model.Create(ctx, &seedProjects[i]); err != nil {
				return err
			}
		}
		projects = seedProjects
	}

	existingTasks, err := model.Query[models.Task]().WhereEq("user_id", demoUser.ID).Count(ctx)
	if err != nil {
		return err
	}
	if existingTasks > 0 {
		return nil
	}

	today := time.Now()
	dayOffset := func(days int) *string {
		s := today.AddDate(0, 0, days).Format("2006-01-02")
		return &s
	}

	backendID := &projects[0].ID
	svelteID := &projects[1].ID
	devopsID := &projects[2].ID

	samples := []models.Task{
		{
			UserID:      demoUser.ID,
			ProjectID:   backendID,
			Title:       "Set up PostgreSQL & forward-only migrations",
			Description: text("Verify Docker Compose database port, run schema migrations, and confirm RefreshDatabase test isolation."),
			Status:      models.TaskStatusDone,
			Priority:    models.TaskPriorityHigh,
			DueDate:     dayOffset(-2),
		},
		{
			UserID:      demoUser.ID,
			ProjectID:   backendID,
			Title:       "Configure session authentication & rate limiting",
			Description: text("Protect dashboard routes with auth.Authenticate and throttle login attempts with auth.AttemptThrottled."),
			Status:      models.TaskStatusDone,
			Priority:    models.TaskPriorityHigh,
			DueDate:     dayOffset(-1),
		},
		{
			UserID:      demoUser.ID,
			ProjectID:   backendID,
			Title:       "Review authorization policies for tasks",
			Description: text("Ensure UpdateTask and DeleteTask abilities enforce strict per-user ownership checks."),
			Status:      models.TaskStatusInProgress,
			Priority:    models.TaskPriorityHigh,
			DueDate:     dayOffset(1),
		},
		{
			UserID:      demoUser.ID,
			ProjectID:   svelteID,
			Title:       "Polish Inertia Svelte Kanban board layout",
			Description: text("Refine drag-and-drop columns, project filter pills, and quick status dropdowns."),
			Status:      models.TaskStatusInProgress,
			Priority:    models.TaskPriorityMedium,
			DueDate:     dayOffset(2),
		},
		{
			UserID:      demoUser.ID,
			ProjectID:   devopsID,
			Title:       "Add feature tests for projects & settings",
			Description: text("Cover project ownership policies, unique names per user, and password updates."),
			Status:      models.TaskStatusTodo,
			Priority:    models.TaskPriorityMedium,
			DueDate:     dayOffset(4),
		},
		{
			UserID:      demoUser.ID,
			ProjectID:   devopsID,
			Title:       "Prepare production binary build",
			Description: text("Run Vite production asset compilation and compile the single Go binary."),
			Status:      models.TaskStatusTodo,
			Priority:    models.TaskPriorityLow,
			DueDate:     dayOffset(6),
		},
		{
			UserID:      demoUser.ID,
			ProjectID:   nil,
			Title:       "Document local developer onboarding",
			Description: text("Add quick start notes for Docker Postgres, migrations, and demo account login."),
			Status:      models.TaskStatusTodo,
			Priority:    models.TaskPriorityLow,
			DueDate:     nil,
		},
	}

	for i := range samples {
		if err := model.Create(ctx, &samples[i]); err != nil {
			return err
		}
	}

	subtasks := []models.Subtask{
		{TaskID: samples[2].ID, Title: "Verify UpdateTask and DeleteTask ownership checks", Completed: true},
		{TaskID: samples[2].ID, Title: "Add ViewTask ability for private attachment downloads", Completed: false},
		{TaskID: samples[3].ID, Title: "Enable HTML5 drag-and-drop across columns", Completed: true},
		{TaskID: samples[3].ID, Title: "Wire Task Detail Drawer with subtasks and attachments", Completed: false},
	}
	for i := range subtasks {
		if err := model.Create(ctx, &subtasks[i]); err != nil {
			return err
		}
	}

	comments := []models.Comment{
		{
			TaskID: samples[2].ID,
			UserID: demoUser.ID,
			Body:   "All cross-tenant PATCH and DELETE requests are covered by feature tests and return 403.",
		},
		{
			TaskID: samples[3].ID,
			UserID: demoUser.ID,
			Body:   "Reverb WebSocket sync is active on port 8085 for multi-tab updates.",
		},
	}
	for i := range comments {
		if err := model.Create(ctx, &comments[i]); err != nil {
			return err
		}
	}

	return nil
}
