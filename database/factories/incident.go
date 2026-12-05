package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Incident = factory.New(func(fake *factory.Faker) models.Incident {
	return models.Incident{
		Kind:  "check",
		Cause: fake.Sentence(),
		State: "open",
	}
})
