package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

// User creates a user whose password is "password".
var User = factory.New(func(fake *factory.Faker) models.User {
	return models.User{
		Username: fake.Unique().UserName(),
		Password: fake.Password(),
	}
})
