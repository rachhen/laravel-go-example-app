package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Payment = factory.New(func(fake *factory.Faker) models.Payment {
	return models.Payment{
		AmountCents: int64(fake.Number(100, 10000)),
		Method:      models.PaymentCard,
		PaidAt:      fake.Now(),
	}
})
