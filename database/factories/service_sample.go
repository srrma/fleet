package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var ServiceSample = factory.New(func(fake *factory.Faker) models.ServiceSample {
	return models.ServiceSample{
		TS:    int64(fake.Number(1_700_000_000, 1_800_000_000)),
		State: "running",
	}
})
