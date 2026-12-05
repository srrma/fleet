package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var AlertRule = factory.New(func(fake *factory.Faker) models.AlertRule {
	return models.AlertRule{
		Metric:    "cpu_pct",
		Op:        ">",
		Threshold: 90,
		Enabled:   true,
		CooldownS: 300,
	}
})
