package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Service = factory.New(func(fake *factory.Faker) models.Service {
	return models.Service{
		Manager: "systemd",
		Name:    fake.Unique().Slug() + ".service",
		Grp:     "services",
		State:   "running",
	}
})
