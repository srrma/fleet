package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Setting = factory.New(func(fake *factory.Faker) models.Setting {
	return models.Setting{
		Key:   fake.Unique().Slug(),
		Value: fake.Word(),
	}
})
