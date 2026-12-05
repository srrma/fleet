package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var CheckSample = factory.New(func(fake *factory.Faker) models.CheckSample {
	return models.CheckSample{
		TS: int64(fake.Number(1_700_000_000, 1_800_000_000)),
		OK: true,
	}
})
