package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var HostSample = factory.New(func(fake *factory.Faker) models.HostSample {
	return models.HostSample{
		TS:        int64(fake.Number(1_700_000_000, 1_800_000_000)),
		CPUPct:    fake.Float(0, 100),
		MemTotal:  8_000_000_000,
		DiskTotal: 100_000_000_000,
	}
})
