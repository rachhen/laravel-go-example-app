package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Product = factory.New(func(fake *factory.Faker) models.Product {
	return models.Product{
		Name:       fake.Word() + " " + fake.Word(),
		SKU:        fake.Unique().Alphanumeric(8),
		PriceCents: int64(fake.Number(500, 20000)),
		Stock:      int64(fake.Number(0, 100)),
		Active:     true,
	}
}).For("workspace", Workspace)
