package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Invoice = factory.New(func(fake *factory.Faker) models.Invoice {
	return models.Invoice{
		Number:     "INV-" + fake.Unique().Alphanumeric(6),
		TotalCents: int64(fake.Number(100, 10000)),
		IssuedAt:   fake.Now(),
	}
})
