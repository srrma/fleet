package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var App = factory.New(func(fake *factory.Faker) models.App {
	return models.App{
		Name:        fake.Unique().Company(),
		Description: fake.Sentence(),
		Icon:        "box",
	}
})
