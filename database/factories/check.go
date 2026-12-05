package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Check = factory.New(func(fake *factory.Faker) models.Check {
	return models.Check{
		Name:      fake.Sentence(),
		Type:      "http",
		Target:    fake.URL(),
		Method:    "GET",
		IntervalS: 60,
		TimeoutS:  8,
		Enabled:   true,
		Grp:       "services",
	}
})
