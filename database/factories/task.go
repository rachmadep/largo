package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Task = factory.New(func(fake *factory.Faker) models.Task {
	description := fake.Sentence()

	return models.Task{
		Title:       fake.Sentence(),
		Description: &description,
		Status:      fake.Pick(models.TaskStatusTodo, models.TaskStatusInProgress, models.TaskStatusDone),
		Priority:    fake.Pick(models.TaskPriorityLow, models.TaskPriorityMedium, models.TaskPriorityHigh),
	}
})
