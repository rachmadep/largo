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
	text := func(s string) *string { return &s }

	samples := []models.Task{
		{
			UserID:      demoUser.ID,
			Title:       "Set up PostgreSQL & forward-only migrations",
			Description: text("Verify Docker Compose database port, run schema migrations, and confirm RefreshDatabase test isolation."),
			Status:      models.TaskStatusDone,
			Priority:    models.TaskPriorityHigh,
			DueDate:     dayOffset(-2),
		},
		{
			UserID:      demoUser.ID,
			Title:       "Configure session authentication & rate limiting",
			Description: text("Protect dashboard routes with auth.Authenticate and throttle login attempts with auth.AttemptThrottled."),
			Status:      models.TaskStatusDone,
			Priority:    models.TaskPriorityHigh,
			DueDate:     dayOffset(-1),
		},
		{
			UserID:      demoUser.ID,
			Title:       "Review authorization policies for tasks",
			Description: text("Ensure UpdateTask and DeleteTask abilities enforce strict per-user ownership checks."),
			Status:      models.TaskStatusInProgress,
			Priority:    models.TaskPriorityHigh,
			DueDate:     dayOffset(1),
		},
		{
			UserID:      demoUser.ID,
			Title:       "Polish Inertia React dashboard layout",
			Description: text("Refine responsive sidebar drawer, KPI summary cards, and quick status dropdowns."),
			Status:      models.TaskStatusInProgress,
			Priority:    models.TaskPriorityMedium,
			DueDate:     dayOffset(2),
		},
		{
			UserID:      demoUser.ID,
			Title:       "Add feature tests for profile & password settings",
			Description: text("Cover email uniqueness ignoring the current user and current_password verification."),
			Status:      models.TaskStatusTodo,
			Priority:    models.TaskPriorityMedium,
			DueDate:     dayOffset(4),
		},
		{
			UserID:      demoUser.ID,
			Title:       "Prepare production binary build",
			Description: text("Run Vite production asset compilation and compile the single Go binary."),
			Status:      models.TaskStatusTodo,
			Priority:    models.TaskPriorityLow,
			DueDate:     dayOffset(6),
		},
		{
			UserID:      demoUser.ID,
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

	return nil
}
