package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var AlertChannel = factory.New(func(fake *factory.Faker) models.AlertChannel {
	return models.AlertChannel{
		Name:    fake.Company(),
		Kind:    "webhook",
		Config:  `{"url":"https://example.invalid/hook"}`,
		Enabled: true,
	}
})
