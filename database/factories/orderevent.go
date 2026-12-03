package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var OrderEvent = factory.New(func(fake *factory.Faker) models.OrderEvent {
	return models.OrderEvent{
		Type:        "note",
		Description: fake.Sentence(),
	}
})
