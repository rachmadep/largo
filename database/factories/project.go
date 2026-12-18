package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Project = factory.New(func(fake *factory.Faker) models.Project {
	description := fake.Sentence()

	return models.Project{
		Name:        fake.Company() + " " + fake.Alphanumeric(4),
		Description: &description,
		Color:       fake.Pick(models.ProjectColors...),
	}
})
