package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Host = factory.New(func(fake *factory.Faker) models.Host {
	return models.Host{
		Name:     fake.Unique().UserName(),
		Address:  fake.IPv4(),
		Port:     22,
		Username: fake.UserName(),
		Enabled:  true,
		Manager:  "systemd",
	}
})
