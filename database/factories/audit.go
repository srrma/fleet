package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Audit = factory.New(func(fake *factory.Faker) models.Audit {
	return models.Audit{
		User:   "operator",
		Action: "login",
		Target: "operator",
		Detail: "signed in",
		IP:     "127.0.0.1",
	}
})
