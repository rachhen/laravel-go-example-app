package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var OrderItem = factory.New(func(fake *factory.Faker) models.OrderItem {
	price := int64(fake.Number(100, 10000))
	quantity := int64(fake.Number(1, 5))

	return models.OrderItem{
		ProductName:    fake.Word(),
		SKU:            fake.Unique().Alphanumeric(8),
		UnitPriceCents: price,
		Quantity:       quantity,
		LineTotalCents: price * quantity,
	}
})
