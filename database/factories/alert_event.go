package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var AlertEvent = factory.New(func(fake *factory.Faker) models.AlertEvent {
	return models.AlertEvent{
		Subject: "test",
		Message: "test alert",
		TS:      int64(fake.Number(1_700_000_000, 1_800_000_000)),
		OK:      true,
	}
})
