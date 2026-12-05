package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var AppService = factory.New(func(fake *factory.Faker) models.AppService {
	return models.AppService{
		Position: int64(fake.Number(0, 100)),
	}
})
