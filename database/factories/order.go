package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Order = factory.New(func(fake *factory.Faker) models.Order {
	return models.Order{
		Number:   "ORD-" + fake.Unique().Alphanumeric(6),
		Status:   models.OrderPending,
		PlacedAt: fake.Now(),
	}
})
